package insertorders

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
	"log"

	"wbtest/internal/model"

	kfkg "github.com/segmentio/kafka-go"

	"github.com/google/uuid"
)

func (s *Service) RunProducer(ctx context.Context) {
	log.Printf("insertorders.RunConsumer(): start producer...")

	writer := s.kafka.NewWriter("test_topic")
	defer writer.Close()

	ticker := time.NewTicker(1 * time.Millisecond)
	defer ticker.Stop()

	messageCount := 0

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			messageCount++

			var order model.Order
			if messageCount%25 == 0 {
				order = createInvalidOrder()
			} else {
				order = createValidOrder(messageCount)
			}

			// Конвертируем в JSON
			jsonData, err := json.Marshal(order)
			if err != nil {
				continue
			}

			// Отправляем в Kafka
			err = writer.WriteMessages(ctx, kfkg.Message{
				Key:   []byte(order.OrderUID),
				Value: jsonData,
			})
		}
	}

	log.Printf("insertorders.RunConsumer(): stop producer")
}

func createValidOrder(id int) model.Order {
	order := model.Order{
		OrderUID:        fmt.Sprintf("%s-%d", uuid.New(), id),
		TrackNumber:     "WBILMTESTTRACK",
		Entry:           "WBIL",
		Locale:          "en",
		CustomerID:      "test",
		DeliveryService: "meest",
		Shardkey:        "9",
		SmID:            99,
		DateCreated:     generateRandomTime(),
		OofShard:        "1",
	}

	// Delivery
	order.Delivery.Name = "Test Testov"
	order.Delivery.Phone = "+9720000000"
	order.Delivery.Zip = "2639809"
	order.Delivery.City = "Kiryat Mozkin"
	order.Delivery.Address = "Ploshad Mira 15"
	order.Delivery.Region = "Kraiot"
	order.Delivery.Email = "test@gmail.com"

	// Payment
	order.Payment.Transaction = order.OrderUID
	order.Payment.Currency = "USD"
	order.Payment.Provider = "wbpay"
	order.Payment.Amount = 1817
	order.Payment.PaymentDT = 1637907727
	order.Payment.Bank = "alpha"
	order.Payment.DeliveryCost = 1500
	order.Payment.GoodsTotal = 317
	order.Payment.CustomFee = 0

	// Items
	order.Items = []model.Item{
		{
			ChrtID:      9934930,
			TrackNumber: order.TrackNumber,
			Price:       453,
			Rid:         "ab4219087a764ae0btest",
			Name:        "Mascaras",
			Sale:        30,
			Size:        "0",
			TotalPrice:  317,
			NmID:        2389212,
			Brand:       "Vivienne Sabo",
			Status:      202,
		},
	}

	return order
}

func createInvalidOrder() model.Order {
	order := createValidOrder(rand.Intn(1000))
	order.OrderUID = "" // Пустой order_uid
	return order
}

func generateRandomTime() time.Time {
	now := time.Now()
	// Случайное смещение от -5 до +5 дней
	randomOffset := time.Duration(rand.Intn(10)-5) * 24 * time.Hour
	return now.Add(randomOffset)
}
