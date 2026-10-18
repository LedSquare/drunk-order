package kafkaproducer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/IBM/sarama"
)

type Producer struct {
	p sarama.SyncProducer
}

var (
	pkgBrokers = []string{"kafka:9092"}
)

func NewConfig() *sarama.Config {
	cfg := sarama.NewConfig()
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 5
	cfg.Producer.Return.Successes = true
	cfg.Producer.Idempotent = true
	cfg.Net.MaxOpenRequests = 1

	return cfg
}

func New(brokers []string, cfg *sarama.Config) (*Producer, error) {
	if len(brokers) == 0 {
		brokers = pkgBrokers
	}
	p, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}

	return &Producer{p: p}, nil
}

func (p *Producer) Close() error { return p.p.Close() }

func (p *Producer) Send(ctx context.Context, topic string, msg []byte) error {
	part, off, err := p.p.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(msg),
	})
	if err != nil {
		return err
	}

	slog.Debug(fmt.Sprintf("kafka send message to topic: %s", topic), "part", part, "off", off)

	return nil
}
