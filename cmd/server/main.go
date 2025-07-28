package main

import (
	"context"
	"estacionamiento-backend/internal/device"
	"estacionamiento-backend/internal/handlers"
	"estacionamiento-backend/internal/network"
	"estacionamiento-backend/internal/ws"
	"log"
	"os"
	"os/signal"
	"sync"
)

func main() {
	wg := &sync.WaitGroup{}
	udpServer, ctx, cancel := network.NewServer(":8765", context.Background(), wg)
	updatesChan := udpServer.StatusHandler().Chan()
	wsServer := ws.NewWebSocketServer(":5555", updatesChan, ctx, wg)
	defer func() {
		cancel()
		wg.Wait()
		log.Println("All services had been closed.")
	}()

	if err := udpServer.Start(); err != nil {
		log.Fatalln("Failed to start server:", err)
	}

	udpServer.ConfigureDatabase("postgres://root:root@localhost/estacionamiento?sslmode=disable")
	go udpServer.Listen()
	go wsServer.Start()
	go wsServer.Run()

	sbh := handlers.NewServerboundPacketsHandler(udpServer, device.NewRepositoryImpl(udpServer.Pool()))
	sbh.RegisterHandlers()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, os.Kill)
	<-signalChan
}
