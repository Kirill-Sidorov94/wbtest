package insertorders

import (
	"context"
	"time"

	kfk "wbtest/internal/kafka"
	"wbtest/internal/model"
)

type kafka interface {
	NewReader(topic, groupID string) kfk.Reader
	NewWriter(topic string) kfk.Writer
}

type redis interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
}

type orderRepo interface {
	Create(ctx context.Context, order *model.Order) error
}

type Options struct {
	Kafka     kafka
	Redis     redis
	OrderRepo orderRepo
}

type Service struct {
	kafka     kafka
	redis     redis
	orderRepo orderRepo
}

func New(o *Options) *Service {
	return &Service{
		kafka:     o.Kafka,
		redis:     o.Redis,
		orderRepo: o.OrderRepo,
	}
}

func (s *Service) Call(ctx context.Context) {
	s.RunConsumer(ctx)
}

func (s *Service) SendFakeDataProcess(ctx context.Context) {
	s.RunProducer(ctx)
}
