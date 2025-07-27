package main

import (
	"context"
	"estacionamiento-backend/internal/device"
	"estacionamiento-backend/internal/handlers"
	"estacionamiento-backend/internal/network"
	"log"
	"os"
	"os/signal"
)

func main() {
	server, _, cancel := network.NewServer(":8765", context.Background())
	defer cancel()

	if err := server.Start(); err != nil {
		log.Fatalln("Failed to start server:", err)
	}

	server.ConfigureDatabase("postgres://root:root@localhost/estacionamiento?sslmode=disable")
	go server.Listen()

	sbh := handlers.NewServerboundPacketsHandler(server, device.NewRepositoryImpl(server.Pool()))
	sbh.RegisterHandlers()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, os.Kill)
	<-signalChan
}
