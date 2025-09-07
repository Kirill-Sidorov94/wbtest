package getorder

import(
	"context"
	"testing"
	"errors"
	"time"

	rds "wbtest/internal/redis"
	"wbtest/internal/repository/orderrepo"
	"wbtest/internal/model"
)

func TestGetOrder_Call_Success_FindInRedis(t *testing.T) {
	order := &model.Order{OrderUID: "test-uid"}
	data, _ := order.Marshal()

	mockRedis := rds.NewMock(map[string]any{
    	order.OrderUID: data,
	}, nil)
	mockRepo := orderrepo.NewMock(make(map[string]model.Order, 1), nil)
	service := New(&Options{Redis: mockRedis, OrderRepo: mockRepo})
	result, err := service.Call(context.Background(), order.OrderUID)
	if err != nil {
		t.Errorf("Unexpected err: %s", err.Error())
	}

	if result.OrderUID != order.OrderUID {
	    t.Errorf("Expected %s, got %s", order.OrderUID, result.OrderUID)
	}
}

func TestGetOrder_Call_Success_FindInRepo(t *testing.T) {
	order := &model.Order{OrderUID: "test-uid"}

	mockRedis := rds.NewMock(make(map[string]any, 1), nil)
	mockRepo := orderrepo.NewMock(map[string]model.Order{
		order.OrderUID: *order,
	}, nil)
	service := New(&Options{Redis: mockRedis, OrderRepo: mockRepo})
	result, err := service.Call(context.Background(), order.OrderUID)
	if err != nil {
		t.Errorf("Unexpected err: %s", err.Error())
	}

	if result.OrderUID != order.OrderUID {
	    t.Errorf("Expected %s, got %s", order.OrderUID, result.OrderUID)
	}

	time.Sleep(1 * time.Second)

	cacheDataOrder, _ := mockRedis.Get(context.Background(), order.OrderUID)
	if cacheDataOrder == nil {
		t.Errorf("Not cached order %s", order.OrderUID)
	}
}

func TestGetOrder_Call_NotFound(t *testing.T) {
	orderUID := "test-uid"
	mockRedis := rds.NewMock(make(map[string]any, 1), nil)
	mockRepo := orderrepo.NewMock(make(map[string]model.Order, 1), nil)
	service := New(&Options{Redis: mockRedis, OrderRepo: mockRepo})
	_, err := service.Call(context.Background(), orderUID)
	if !errors.Is(err, NotFoundErr) {
		t.Errorf("Unexpected err: %s", err.Error())
	}
}