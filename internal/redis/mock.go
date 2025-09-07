package redis

import (
	"context"
	"time"
)

type MockRedis struct {
	dataMap map[string]any
	err  error
}

func NewMock(dataMap map[string]any, err error) *MockRedis {
	return &MockRedis{dataMap: dataMap, err: err}
}

func (m *MockRedis) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	if m.err != nil {
		return m.err
	}

	m.dataMap[key] = value
	return nil
}

func (m *MockRedis) Get(ctx context.Context, key string) (any, error) {
	if m.err != nil {
		return nil, m.err
	}

	data, ok := m.dataMap[key]
	if !ok {
		return nil, NotFoundErr
	}

	return data, nil
}
