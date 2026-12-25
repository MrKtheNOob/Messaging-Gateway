package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"gateway/controllers"
	"gateway/repository"
	"gateway/services"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load() // optional: in production the variables come from the environment

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()
	db, err := repository.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalln("Error opening database :", err)
	}
	if err := repository.Migrate(ctx, db); err != nil {
		log.Fatalln("Error migrating database :", err)
	}

	notifications := repository.NewNotificationRepository(db)
	attempts := repository.NewAttemptRepository(db)
	messageService := services.NewMessageService(notifications, attempts)
	apiKey := os.Getenv("GATEWAY_API_KEY")
	if apiKey == "" {
		log.Fatalln("GATEWAY_API_KEY is not set") // an empty key would let requests without a key through
	}
	sendController := controllers.NewSendController(messageService, apiKey)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/messages", sendController.Send)

	log.Println("Gateway listening on :" + port)
	log.Fatalln(http.ListenAndServe(":"+port, mux))
}
