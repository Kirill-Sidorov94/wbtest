package orderrepo

import (
	"context"

	"wbtest/internal/model"
)

type MockRepo struct {
	ordersMap map[string]model.Order
	error  error
}

func NewMock(ordersMap map[string]model.Order, err error) *MockRepo {
	return &MockRepo{
		ordersMap: ordersMap,
		error:  err,
	}
}

func (m *MockRepo) Create(ctx context.Context, order *model.Order) error {
	if m.error != nil {
		return m.error
	}
	if order == nil {
		return orderCreateNilErr
	}
	
	m.ordersMap[order.OrderUID] = *order
	return nil
}

func (m *MockRepo) FindByForUID(ctx context.Context, uid string) (*model.Order, error) {
	if m.error != nil {
		return nil, m.error
	}
	
	order, ok := m.ordersMap[uid]
	if !ok {
		return nil, NotFoundErr
	}
	
	return &order, nil
}

func (m *MockRepo) GetAll(ctx context.Context, filters *GetAllFilters) ([]model.Order, error) {
	if m.error != nil {
		return nil, m.error
	}
	
	orders := make([]model.Order, 0, len(m.ordersMap))
	for _, order := range m.ordersMap {
		orders = append(orders, order)
	}
	
	return orders, nil
}