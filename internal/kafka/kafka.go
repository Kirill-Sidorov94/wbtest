package kafka

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"net"

	"github.com/segmentio/kafka-go"
)

type Reader interface {
	ReadMessage(ctx context.Context) (kafka.Message, error)
	CommitMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type Writer interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type KafkaInterface interface {
	NewReader(topic, groupID string) Reader
	NewWriter(topic string) Writer
}

type Options struct {
	BrokersUri string
}

type Kafka struct {
	brokers []string
}

func New(o *Options) (KafkaInterface, error) {
	log.Println("kafka.New(): initialize conn with kafka")
	k := &Kafka{brokers: strings.Split(o.BrokersUri, ",")}

	if err := k.healthCheck(context.Background()); err != nil {
		return nil, fmt.Errorf("kafka.New(): %w", err)
	}

	log.Println("kafka.New(): initialize conn with kafka successful")
	return k, nil
}

func (k *Kafka) healthCheck(ctx context.Context) error {
	log.Println("kafka.healthCheck(): check health...")

	conn, err := net.DialTimeout("tcp", k.brokers[0], 5*time.Second)
    if err != nil {
        return fmt.Errorf("kafka.healthCheck(): failed to connect to kafka: %w", err)
    }
    defer conn.Close()

    log.Println("kafka.healthCheck(): health check successful: connection established")
	return nil
}

func (k *Kafka) NewReader(topic, groupID string) Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:  k.brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,
		MaxBytes: 10e6,
		MaxWait:  1 * time.Millisecond,
	})
}

func (k *Kafka) NewWriter(topic string) Writer {
	return &kafka.Writer{
		Addr:     kafka.TCP(k.brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
}
