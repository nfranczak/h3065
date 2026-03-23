package main

import (
	"context"
	"h3065"

	servo "go.viam.com/rdk/components/servo"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
)

func main() {
	err := realMain()
	if err != nil {
		panic(err)
	}
}

func realMain() error {
	ctx := context.Background()
	logger := logging.NewLogger("cli")

	deps := resource.Dependencies{}

	cfg := h3065.Config{
		Board: "board",
		Pin:   "1",
	}

	// Note: this will fail without a real board in deps.
	// Use this as a starting point for local testing with a connected board.
	thing, err := h3065.NewH3065(ctx, deps, servo.Named("foo"), &cfg, logger)
	if err != nil {
		return err
	}
	defer thing.Close(ctx)

	return nil
}
