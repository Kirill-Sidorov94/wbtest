package restorecache

import (
	"context"
	"log"
	"sync"
	"time"

	"wbtest/internal/model"
	"wbtest/internal/repository/orderrepo"
)

const (
	workerSize = 4
	ttl        = 15 * time.Minute
)

type orderRepo interface {
	GetAll(ctx context.Context, filters *orderrepo.GetAllFilters) ([]model.Order, error)
}

type redis interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
}

type Options struct {
	OrderRepo orderRepo
	Redis     redis
}

type Service struct {
	orderRepo orderRepo
	redis     redis
}

func New(o *Options) *Service {
	return &Service{orderRepo: o.OrderRepo, redis: o.Redis}
}

func (s *Service) Call(ctx context.Context) {
	dc := time.Now()
	orders, err := s.orderRepo.GetAll(ctx, &orderrepo.GetAllFilters{DateCreated: &dc})
	if err != nil {
		log.Printf("restorecache.Call(): %v", err)
		return
	}
	if len(orders) < 1 {
		return
	}
	log.Printf("restorecache.Call(): will restore %d orders", len(orders))
	channel := make(chan model.Order, len(orders))
	var wg sync.WaitGroup
	for i := 0; i < workerSize; i++ {
		idx := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					log.Printf("restorecache.Call(): worker %d: context cancel", idx)
					return
				case order, ok := <-channel:
					if !ok {
						log.Printf("restorecache.Call(): worker %d: channel close", idx)
						return
					}

					cache, err := order.Marshal()
					if err != nil {
						log.Printf("restorecache.Call(): worker %d: %v", idx, err)
					} else {
						if err := s.redis.Set(ctx, order.OrderUID, cache, ttl); err != nil {
							log.Printf("restorecache.Call(): worker %d: %v", idx, err)
						}
					}
				}
			}
		}()
	}

	for i := range orders {
		channel <- orders[i]
	}

	close(channel)
	log.Println("restorecache.Call(): chanel close")

	wg.Wait()
}
