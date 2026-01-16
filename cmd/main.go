package main

import (
	"log/slog"

	"github.com/DevKayoS/go-notePad/internal/api"
)

func main() {
	r := api.SetupAPI()

	if err := r.Run(":3100"); err != nil {
		slog.Error("Failed to run API: ", err)
	}

	slog.Info("API is running")
}
