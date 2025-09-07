package getorder

import (
	"context"

	"wbtest/internal/model"
)

type MockService struct {
	returnOrder *model.Order
	returnError error
}

func NewMock(order *model.Order, err error) *MockService {
	return &MockService{returnOrder: order, returnError: err}
}

func (m *MockService) Call(ctx context.Context, uid string) (*model.Order, error) {
	return m.returnOrder, m.returnError
}