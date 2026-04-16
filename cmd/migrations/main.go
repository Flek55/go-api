package main

import (
	"bookings-api/internal/app"
	"bookings-api/internal/config"
	"bookings-api/internal/migrations"
	"log"
)

func main() {
	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}
	db, err := app.NewPostgresDatabase(cfg.Dsn)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	if err = migrations.Run(db); err != nil {
		log.Fatalf("Error migrating databse: %v", err)
	}
}
