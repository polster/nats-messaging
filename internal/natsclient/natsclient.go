package natsclient

import (
	"context"
	"fmt"
	"time"
	"github.com/nats-io/nats.go"
)

const (
	DefaultStream  = "POC_EVENTS"
	DefaultSubject = "poc.events"
)

type Options struct {
	NATSURL string
	Stream  string
	Subject string
}

func (o Options) withDefaults() Options {
	if o.NATSURL == "" {
		o.NATSURL = "nats://localhost:4222"
	}
	if o.Stream == "" {
		o.Stream = DefaultStream
	}
	if o.Subject == "" {
		o.Subject = DefaultSubject
	}
	return o
}

func Connect(ctx context.Context, opts Options) (*nats.Conn, nats.JetStreamContext, Options, error) {
	opts = opts.withDefaults()

	nc, err := nats.Connect(opts.NATSURL, nats.Name("poc-client"))
	if err != nil {
		return nil, nil, Options{}, fmt.Errorf("connect nats: %w", err)
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, nil, Options{}, fmt.Errorf("jetstream: %w", err)
	}

	select {
	case <-ctx.Done():
		nc.Close()
		return nil, nil, Options{}, ctx.Err()
	default:
	}

	return nc, js, opts, nil
}

func EnsureStream(ctx context.Context, js nats.JetStreamContext, stream, subject string) error {
	info, err := js.StreamInfo(stream)
	if err == nil && info != nil {
		return nil
	}
	if err != nil && err != nats.ErrStreamNotFound {
		return fmt.Errorf("stream info: %w", err)
	}

	_, err = js.AddStream(&nats.StreamConfig{
		Name:      stream,
		Subjects:  []string{subject},
		Storage:   nats.FileStorage,
		Retention: nats.LimitsPolicy,
		MaxAge:    24 * time.Hour,
	})
	if err != nil {
		return fmt.Errorf("add stream: %w", err)
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
