package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	kafkago "github.com/segmentio/kafka-go"

	"github.com/kuohu233/alert-system/internal/model"
)

type EventHandler func(ctx context.Context, event *model.AlertEvent) error

type AlertConsumer struct {
	reader *kafkago.Reader
}

func NewAlertConsumer(broker, topic, groupID string) *AlertConsumer {
	return &AlertConsumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers: []string{broker},
			Topic:   topic,
			GroupID: groupID,
		}),
	}
}

func (c *AlertConsumer) Start(ctx context.Context, handle EventHandler) {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			log.Printf("kafka fetch error: %v", err)
			continue
		}

		var event model.AlertEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("invalid message, skipping: %v", err)
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}

		if err := handle(ctx, &event); err != nil {
			log.Printf("failed to handle event %s: %v", event.ID, err)
			continue
		}

		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("commit error: %v", err)
		}
	}
}

func (c *AlertConsumer) Close() error {
	return c.reader.Close()
}
