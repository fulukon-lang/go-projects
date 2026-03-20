package main

import (
	"log/slog"
	"os"

	"github.com/fulukon/go-work/app"
)

func main() {
	if err := app.Run(); err != nil {
		slog.Error("ERROR", "err", err)
		os.Exit(-1)
	}
}
