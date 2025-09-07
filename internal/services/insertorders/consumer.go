package insertorders

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"wbtest/internal/model"
)

const (
	consumerWorkerSize = 4
	ttl                = 15 * time.Minute
)

func (s *Service) RunConsumer(ctx context.Context) {
	log.Printf("insertorders.RunConsumer(): start cosumer...")
	var wg sync.WaitGroup
	reader := s.kafka.NewReader("test_topic", "test")
	defer reader.Close()

	for i := 0; i < consumerWorkerSize; i++ {
		idx := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					log.Printf("insertorders.RunConsumer(): worker %d stopped", idx)
					return
				default:
					msg, err := reader.ReadMessage(ctx)
					if err != nil {
						if err == context.Canceled {
							return
						}
						log.Printf("insertorders.RunConsumer(): worker %d error: %v", idx, err)
						continue
					}

					var order model.Order
					if err := json.Unmarshal(msg.Value, &order); err != nil {
						log.Printf("insertorders.RunConsumer(): worker %d JSON unmarshal error: %v", idx, err)
						continue
					}

					if err := order.Validate(); err != nil {
						log.Printf("insertorders.RunConsumer(): worker %d received invalid order: %v", idx, err)
						reader.CommitMessages(ctx, msg)
						continue
					}

					if err := s.orderRepo.Create(ctx, &order); err != nil {
						log.Printf("insertorders.RunConsumer(): worker %d : %v", idx, err)
						continue
					}

					cache, err := order.Marshal()
					if err != nil {
						log.Printf("insertorders.RunConsumer(): worker %d: %v", idx, err)
					} else {
						if err := s.redis.Set(ctx, order.OrderUID, cache, ttl); err != nil {
							log.Printf("insertorders.RunConsumer(): worker %d: %v", idx, err)
						}
					}

					if err := reader.CommitMessages(ctx, msg); err != nil {
						log.Printf("insertorders.RunConsumer(): worker %d commit error: %v", idx, err)
					}
				}
			}
		}()
	}

	wg.Wait()
	log.Printf("insertorders.RunConsumer(): all workers stopped")
}
