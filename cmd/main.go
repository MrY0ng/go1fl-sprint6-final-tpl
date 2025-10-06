package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создание логгера
	logger := log.New(os.Stdout, "MORSE_CONVERTER: ", log.LstdFlags|log.Lshortfile)

	// Создание сервера
	srv := server.NewServer(logger)

	// Запуск сервера
	logger.Println("starting server")
	err := srv.Server.ListenAndServe()
	if err != nil {
		logger.Fatalf("server failed to start: %v", err)
	}
}
