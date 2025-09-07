package insertorders

import (
	"context"
	"testing"
	"time"
	"fmt"

	kfk "wbtest/internal/kafka"
	rds "wbtest/internal/redis"
	"wbtest/internal/model"
	"wbtest/internal/repository/orderrepo"

	kfkg "github.com/segmentio/kafka-go"

)

func TestInsertOrders_RunConsumer_Success(t *testing.T) {
	testValidData := []string{
		"",
		"test-uid0",
		"test-uid1",
		"test-uid2",
	}

	var messages []kfkg.Message

	for i := range testValidData {
		key := fmt.Sprintf("key%d", i)
		value := fmt.Sprintf(`{"order_uid": "%s"}`, testValidData[i])
		messages = append(messages, kfkg.Message{
			Key: []byte(key), 
			Value: []byte(value),
		})
	}

	mockRedis := rds.NewMock(make(map[string]any, len(messages)), nil)
	mockRepo := orderrepo.NewMock(make(map[string]model.Order, len(messages)), nil)

	mockKafka := &kfk.MockKafka{}
	var messageIndex int
	mockReader := &kfk.MockReader{
		ReadMessageFunc: func(ctx context.Context) (kfkg.Message, error) {
			if messageIndex >= len(messages) {
				// Имитируем закрытие контекста после обработки всех сообщений
				<-ctx.Done()
				return kfkg.Message{}, ctx.Err()
			}
			
			msg := messages[messageIndex]
			messageIndex++
			return msg, nil
		},
		CommitMessagesFunc: func(ctx context.Context, msgs ...kfkg.Message) error {
			return nil
		},
		CloseFunc: func() error {
			return nil
		},
	}
	mockKafka.NewReaderFunc = func(topic, groupID string) kfk.Reader {
		if topic != "test_topic" {
			t.Errorf("Expected topic 'test_topic', got '%s'", topic)
		}
		if groupID != "test" {
			t.Errorf("Expected groupID 'test-group', got '%s'", groupID)
		}
		return mockReader
	}

	insertOrdersService := New(&Options{
		OrderRepo: mockRepo,
		Kafka:     mockKafka,
		Redis:     mockRedis,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	insertOrdersService.RunConsumer(ctx)

	orders, _ := mockRepo.GetAll(context.Background(), nil)
	if len(orders) == 0 {
		t.Errorf("Empty orders repo")
	}
}