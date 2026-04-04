package rabbitmq

import (
	"context"
	"encoding/json"
	"estacionamiento-backend/internal/domain/events"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type EventBus struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	exchange string
}

func NewEventBus(url, exchange string) (*EventBus, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq dial: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("rabbitmq channel: %w", err)
	}

	if err := channel.ExchangeDeclare(
		exchange,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("rabbitmq declare exchange: %w", err)
	}

	return &EventBus{
		conn:     conn,
		channel:  channel,
		exchange: exchange,
	}, nil
}

func (b *EventBus) Publish(ctx context.Context, topic string, ev events.Event) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}
	if err := b.channel.PublishWithContext(ctx,
		b.exchange,
		topic,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Type:         ev.Type(),
			Body:         body,
		},
	); err != nil {
		return fmt.Errorf("publish rabbitmq message: %w", err)
	}

	return nil
}

func (b *EventBus) Subscribe(_ context.Context, _ string) (<-chan events.Envelope, func()) {
	ch := make(chan events.Envelope)
	close(ch)
	return ch, func() {}
}

func (b *EventBus) Close() error {
	if b == nil {
		return nil
	}
	if err := b.channel.Close(); err != nil {
		_ = b.conn.Close()
		return err
	}
	return b.conn.Close()
}
