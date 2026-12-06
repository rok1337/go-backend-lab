package main

import (
	"log"

	"github.com/rok1337/Devboard/internal/handler"
	"github.com/rok1337/Devboard/internal/server"
)


func main() {
	srv := server.New(":8080")

	healthHander := handler.NewHealthHandler()

	srv.RegisterRoutes("GET /health", healthHander)
	srv.RegisterRoutes("GET /ready", healthHander) 

	log.Println("servidor iniciando en :8080")
	if err := srv.Start(); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}