// kafka_mock.go
package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
)

// MockReader реализует интерфейс Reader
type MockReader struct {
	ReadMessageFunc    func(ctx context.Context) (kafka.Message, error)
	CommitMessagesFunc func(ctx context.Context, msgs ...kafka.Message) error
	CloseFunc          func() error
}

func (m *MockReader) ReadMessage(ctx context.Context) (kafka.Message, error) {
	if m.ReadMessageFunc != nil {
		return m.ReadMessageFunc(ctx)
	}
	return kafka.Message{}, nil
}

func (m *MockReader) CommitMessages(ctx context.Context, msgs ...kafka.Message) error {
	if m.CommitMessagesFunc != nil {
		return m.CommitMessagesFunc(ctx, msgs...)
	}
	return nil
}

func (m *MockReader) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

// MockWriter реализует интерфейс Writer
type MockWriter struct {
	WriteMessagesFunc func(ctx context.Context, msgs ...kafka.Message) error
	CloseFunc         func() error
}

func (m *MockWriter) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	if m.WriteMessagesFunc != nil {
		return m.WriteMessagesFunc(ctx, msgs...)
	}
	return nil
}

func (m *MockWriter) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

// MockKafka реализует интерфейс KafkaInterface
type MockKafka struct {
	NewReaderFunc func(topic, groupID string) Reader
	NewWriterFunc func(topic string) Writer
}

func (m *MockKafka) NewReader(topic, groupID string) Reader {
	if m.NewReaderFunc != nil {
		return m.NewReaderFunc(topic, groupID)
	}
	return &MockReader{}
}

func (m *MockKafka) NewWriter(topic string) Writer {
	if m.NewWriterFunc != nil {
		return m.NewWriterFunc(topic)
	}
	return &MockWriter{}
}
