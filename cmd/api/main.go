package main

import (
	"bookings-api/internal/http"
	"log"
)

// @title Room Booking API
// @version 1.0
// @description API сервиса бронирования переговорок.
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := http.Run(); err != nil {
		log.Fatal(err)
	}
}
