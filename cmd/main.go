package main

import (
	"context"
	"log"
	"log/slog"

	"github.com/DevKayoS/go-notePad/internal/api"
	"github.com/DevKayoS/go-notePad/internal/store/pgstore/database"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  Arquivo .env não encontrado, usando variáveis de ambiente do sistema")
	}

	ctx := context.Background()

	if err := database.Init(ctx); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	defer database.Close()

	r := api.SetupAPI()

	if err := r.Run(":3100"); err != nil {
		slog.Error("Failed to run API: ", err)
	}

	slog.Info("API is running")
}
