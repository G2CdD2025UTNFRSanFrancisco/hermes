package main

import (
	"context"
	"estacionamiento-backend/internal/device"
	"estacionamiento-backend/internal/handlers"
	"estacionamiento-backend/internal/logs"
	"estacionamiento-backend/internal/network"
	"estacionamiento-backend/internal/ws"
	"os"
	"os/signal"
	"sync"
)

func main() {
	wg := &sync.WaitGroup{}
	udpServer, ctx, cancel := network.NewServer(":8765", context.Background(), wg)
	wsServer := ws.NewWebSocketServer(":5555", udpServer.StatusHandler(), ctx, wg)
	defer func() {
		cancel()
		wg.Wait()
		logs.Logger.Info("All services closed")
	}()

	if err := udpServer.Start(); err != nil {
		logs.Logger.Error("Failed to start UDP server", "error", err)
		return
	}

	if err := udpServer.ConfigureDatabase("postgres://root:root@localhost/estacionamiento?sslmode=disable"); err != nil {
		logs.Logger.Error("Failed to configure database", "error", err)
	}
	logs.Logger.Info("Database connection established")
	go udpServer.Listen()
	logs.Logger.Info("UDP Server Listening")
	go wsServer.Start()
	go wsServer.Run()
	logs.Logger.Info("WebSocket Server Listening")

	sbh := handlers.NewServerboundPacketsHandler(udpServer, device.NewRepositoryImpl(udpServer.Pool()))
	sbh.RegisterHandlers()
	logs.Logger.Info("Packet handlers registered")

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, os.Kill)
	<-signalChan
	logs.Logger.Info("Shutdown signal received")
}
