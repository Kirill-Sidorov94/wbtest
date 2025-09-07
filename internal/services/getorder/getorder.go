package getorder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"wbtest/internal/model"
	"wbtest/internal/repository/orderrepo"
	rds "wbtest/internal/redis"
)

const (
	timeout = 5 * time.Second
	ttl     = 15 * time.Minute
)

var (
	NotFoundErr = errors.New("order not found")
)

type redis interface {
	Set(ctx context.Context, key string, value any, expiration time.Duration) error
	Get(ctx context.Context, key string) (any, error)
}

type orderRepo interface {
	FindByForUID(ctx context.Context, uid string) (*model.Order, error)
}

type Options struct {
	Redis     redis
	OrderRepo orderRepo
}

type Service struct {
	redis     redis
	orderRepo orderRepo
}

func New(o *Options) *Service {
	return &Service{redis: o.Redis, orderRepo: o.OrderRepo}
}

func (s *Service) Call(ctx context.Context, uid string) (*model.Order, error) {
	data, err := s.redis.Get(ctx, uid)
	if err != nil {
		if !errors.Is(err, rds.NotFoundErr) {
			log.Printf("getorder.Call(): %v", err)
		}
	} else {
		order, err := unmarshalCache(data)
		if err != nil {
			log.Printf("getorder.Call(): %v", err)
		} else {
			log.Printf("getorder.Call(): order %s, succesful cached restore", order.OrderUID)
			return order, nil
		}
	}

	order, err := s.orderRepo.FindByForUID(ctx, uid)
	if err != nil {
		if errors.Is(err, orderrepo.NotFoundErr) {
			return nil, NotFoundErr
		}

		return nil, err
	}
	go s.cacheOrder(order)

	return order, nil
}

func (s *Service) cacheOrder(order *model.Order) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cache, err := order.Marshal()
	if err != nil {
		log.Printf("getorder.cacheOrder(): %v", err)
	} else {
		if err := s.redis.Set(ctx, order.OrderUID, cache, ttl); err != nil {
			log.Printf("getorder.cacheOrder(): %v", err)
		}
	}
	log.Printf("getorder.cacheOrder(): order %s, succesful cached", order.OrderUID)
}

func unmarshalCache(data any) (*model.Order, error) {
	var order model.Order

	switch v := data.(type) {
	case string:
		if err := json.Unmarshal([]byte(v), &order); err != nil {
			return nil, fmt.Errorf("getorder.unmarshalCache(): json unmarshal error: %w", err)
		}
	case []byte:
		if err := json.Unmarshal(v, &order); err != nil {
			return nil, fmt.Errorf("getorder.unmarshalCache(): json unmarshal error: %w", err)
		}
	default:
		return nil, fmt.Errorf("getorder.unmarshalCache(): unsupported data type from redis: %T", v)
	}

	return &order, nil
}
