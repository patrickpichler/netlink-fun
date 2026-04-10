package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"github.com/mdlayher/kobject"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := run(ctx, slog.New(slog.NewTextHandler(os.Stdout, nil))); err != nil {
		fmt.Println("error while running:", err)
		os.Exit(1)
	}
}

func mapToGroupValue(m map[string]string) slog.Value {
	attrs := make([]slog.Attr, 0, len(m))
	for k, v := range m {
		attrs = append(attrs, slog.String(k, v))
	}
	return slog.GroupValue(attrs...)
}

func run(ctx context.Context, log *slog.Logger) error {
	c, err := kobject.New()
	if err != nil {
		return fmt.Errorf("error creating kobject client: %w", err)
	}
	defer c.Close()

	go func() {
		<-ctx.Done()
		c.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		event, err := c.Receive()
		if err != nil {
			log.Error("error receiving event", slog.String("err", err.Error()))
			continue
		}

		log.Info("received event",
			slog.String("action", string(event.Action)),
			slog.String("device_path", event.DevicePath),
			slog.String("subsystem", event.Subsystem),
			slog.Any("values", mapToGroupValue(event.Values)),
		)
	}
}
