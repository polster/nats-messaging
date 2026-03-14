package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"nats-messaging-poc/internal/natsclient"
)

func main() {
	var (
		natsURL  = flag.String("nats-url", "nats://localhost:4222", "NATS URL")
		subject  = flag.String("subject", natsclient.DefaultSubject, "NATS subject")
		stream   = flag.String("stream", natsclient.DefaultStream, "JetStream stream")
		interval = flag.Duration("interval", 2*time.Second, "publish interval")
		count    = flag.Int("count", 0, "number of messages to send (0 = unlimited)")
		manual   = flag.Bool("manual", false, "read payloads from stdin")
	)
	flag.Parse()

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

	if *manual {
		if err := runManual(js, opts.Subject); err != nil {
			fatal(err)
		}
		return
	}

	if err := runInterval(js, opts.Subject, *interval, *count); err != nil {
		fatal(err)
	}
}

func runInterval(js nats.JetStreamContext, subject string, interval time.Duration, count int) error {
	if interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	sent := 0
	for {
		msg := natsclient.Message{
			ID:        uuid.NewString(),
			Timestamp: time.Now().UTC(),
			Payload:   fmt.Sprintf("hello-%d", sent+1),
		}

		payload, err := json.Marshal(msg)
		if err != nil {
			return fmt.Errorf("marshal: %w", err)
		}

		if _, err := js.Publish(subject, payload); err != nil {
			return fmt.Errorf("publish: %w", err)
		}

		sent++
		fmt.Printf("sent id=%s payload=%q\n", msg.ID, msg.Payload)

		if count > 0 && sent >= count {
			return nil
		}

		<-ticker.C
	}
}

func runManual(js nats.JetStreamContext, subject string) error {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("payload> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}
		payloadText := strings.TrimSpace(line)
		if payloadText == "" {
			continue
		}

		msg := natsclient.Message{
			ID:        uuid.NewString(),
			Timestamp: time.Now().UTC(),
			Payload:   payloadText,
		}

		payload, err := json.Marshal(msg)
		if err != nil {
			return fmt.Errorf("marshal: %w", err)
		}

		if _, err := js.Publish(subject, payload); err != nil {
			return fmt.Errorf("publish: %w", err)
		}

		fmt.Printf("sent id=%s payload=%q\n", msg.ID, msg.Payload)
	}
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
