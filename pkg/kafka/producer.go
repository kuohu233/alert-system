package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	kafkago "github.com/segmentio/kafka-go"

	"github.com/kuohu233/alert-system/internal/model"
)

type AlertProducer struct {
	writer *kafkago.Writer
}

func NewAlertProducer(broker, topic string) *AlertProducer {
	return &AlertProducer{
		writer: &kafkago.Writer{
			Addr:         kafkago.TCP(broker),
			Topic:        topic,
			Balancer:     &kafkago.Hash{},
			RequiredAcks: kafkago.RequireAll,
		},
	}
}

func (p *AlertProducer) SendAlert(ctx context.Context, event *model.AlertEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal alert event: %w", err)
	}

	err = p.writer.WriteMessages(ctx, kafkago.Message{
		Key:   []byte(event.ClusterID),
		Value: data,
	})
	if err != nil {
		return fmt.Errorf("failed to send alert to kafka: %w", err)
	}
	return nil
}

func (p *AlertProducer) Close() error {
	return p.writer.Close()
}
