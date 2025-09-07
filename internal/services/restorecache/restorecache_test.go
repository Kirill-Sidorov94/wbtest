package restorecache

import(
	"context"
	"testing"
	"time"

	"wbtest/internal/model"
	"wbtest/internal/repository/orderrepo"
	rds "wbtest/internal/redis"
)

func TestRestoreCache_Call_Success(t *testing.T) {
	orders := []model.Order{
		model.Order{OrderUID: "test-uid0"},
		model.Order{OrderUID: "test-uid1"},
		model.Order{OrderUID: "test-uid2"},
		model.Order{OrderUID: "test-uid3"},
		model.Order{OrderUID: "test-uid4"},
		model.Order{OrderUID: "test-uid5"},
		model.Order{OrderUID: "test-uid6"},
	}
	mockOrderMap := make(map[string]model.Order, len(orders))
	for _, order := range orders {
		mockOrderMap[order.OrderUID] = order
	} 

	mockRedis := rds.NewMock(make(map[string]any, len(orders)), nil)
	mockRepo := orderrepo.NewMock(mockOrderMap, nil)
	service := New(&Options{Redis: mockRedis, OrderRepo: mockRepo})
	service.Call(context.Background())
	time.Sleep(3 * time.Second)

	for k, _ := range mockOrderMap{
		cacheDataOrder, _ := mockRedis.Get(context.Background(), k)
		if cacheDataOrder == nil {
			t.Errorf("Not cached order %s", k)
		}
	}
}
