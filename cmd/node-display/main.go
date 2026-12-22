package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/ikondratev/node-display/internal/app"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, close := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer close()

	return app.New().Run(ctx)
}
