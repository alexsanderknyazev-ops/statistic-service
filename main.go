package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"statistic-service/database"
	"statistic-service/kafka"
	"statistic-service/router"
)

func main() {
	// Инициализация БД
	database.InitDB()
	log.Println("Database initialized")

	// Создаем контекст для graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Инициализация и запуск Kafka Consumer в горутине
	go func() {
		log.Println("Starting Kafka consumer...")

		if err := kafka.InitConsumer(); err != nil {
			log.Printf("Failed to start Kafka consumer: %v", err)
			return
		}

		log.Println("Kafka consumer started")

		// Запускаем чтение сообщений
		kafka.ConsumeMessages(ctx)
	}()

	// Инициализация роутера
	r := router.Route()
	log.Println("Router initialized")

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("Shutting down...")
		cancel()
		time.Sleep(1 * time.Second)
		os.Exit(0)
	}()

	port := ":8073"
	log.Printf("Server starting on %s", port)

	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("Server error: ", err)
	}
}
