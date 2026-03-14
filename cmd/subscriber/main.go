package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/nats-io/nats.go"

	"nats-messaging-poc/internal/natsclient"
)

func main() {
	var (
		natsURL   = flag.String("nats-url", "nats://localhost:4222", "NATS URL")
		subject   = flag.String("subject", natsclient.DefaultSubject, "NATS subject")
		stream    = flag.String("stream", natsclient.DefaultStream, "JetStream stream")
		durable   = flag.String("durable", "", "durable consumer name (required)")
		ackWait   = flag.Duration("ack-wait", 30*time.Second, "ack wait duration")
		pullBatch = flag.Int("pull-batch", 10, "pull batch size")
	)
	flag.Parse()

	if *durable == "" {
		fatal(fmt.Errorf("--durable is required"))
	}

	ctx := context.Background()
	nc, js, opts, err := natsclient.Connect(ctx, natsclient.Options{
		NATSURL: *natsURL,
		Stream:  *stream,
		Subject: *subject,
	})
	if err != nil {
		fatal(err)
	}
	defer func() {
		if err := nc.Drain(); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, "nats drain:", err)
		}
	}()

	if err := natsclient.EnsureStream(ctx, js, opts.Stream, opts.Subject); err != nil {
		fatal(err)
	}

	if err := ensureConsumer(js, opts.Stream, opts.Subject, *durable, *ackWait); err != nil {
		fatal(err)
	}

	if err := runPull(js, opts.Subject, *durable, *pullBatch); err != nil {
		fatal(err)
	}
}

func ensureConsumer(js nats.JetStreamContext, stream, subject, durable string, ackWait time.Duration) error {
	info, err := js.ConsumerInfo(stream, durable)
	if err == nil && info != nil {
		return nil
	}
	if err != nil && err != nats.ErrConsumerNotFound {
		return fmt.Errorf("consumer info: %w", err)
	}

	_, err = js.AddConsumer(stream, &nats.ConsumerConfig{
		Durable:       durable,
		FilterSubject: subject,
		AckPolicy:     nats.AckExplicitPolicy,
		AckWait:       ackWait,
		DeliverPolicy: nats.DeliverAllPolicy,
	})
	if err != nil {
		return fmt.Errorf("add consumer: %w", err)
	}

	return nil
}

func runPull(js nats.JetStreamContext, subject, durable string, pullBatch int) error {
	if pullBatch <= 0 {
		return fmt.Errorf("pull-batch must be positive")
	}

	sub, err := js.PullSubscribe(subject, durable)
	if err != nil {
		return fmt.Errorf("pull subscribe: %w", err)
	}

	for {
		msgs, err := sub.Fetch(pullBatch, nats.MaxWait(5*time.Second))
		if err != nil && err != nats.ErrTimeout {
			return fmt.Errorf("fetch: %w", err)
		}
		if err == nats.ErrTimeout {
			continue
		}

		for _, msg := range msgs {
			var decoded natsclient.Message
			if err := json.Unmarshal(msg.Data, &decoded); err != nil {
				fmt.Printf("invalid message: %s\n", string(msg.Data))
				_ = msg.Ack()
				continue
			}

			fmt.Printf("recv durable=%s id=%s payload=%q at=%s\n", durable, decoded.ID, decoded.Payload, decoded.Timestamp.Format(time.RFC3339Nano))
			_ = msg.Ack()
		}
	}
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
