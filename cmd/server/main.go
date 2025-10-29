package main

import (
	"context"
	"estacionamiento-backend/internal/app/device"
	"estacionamiento-backend/internal/config"
	device "estacionamiento-backend/internal/infra/device"
	"estacionamiento-backend/internal/infra/network/udp"
	"estacionamiento-backend/internal/infra/network/ws"
	"estacionamiento-backend/internal/log"
	"fmt"
	"os"
	"os/signal"
	"sync"
)

func main() {
	cfg := config.LoadConfig()
	wg := &sync.WaitGroup{}
	udpServer, ctx, cancel := udp.NewServer(fmt.Sprintf(":%s", cfg.UDPPort), context.Background(), wg)
	wsServer := ws.NewWebSocketServer(fmt.Sprintf(":%s", cfg.HttpPort), udpServer.StatusHandler(), ctx, wg)
	defer func() {
		cancel()
		wg.Wait()
		log.Logger.Info("All services closed")
	}()

	if err := udpServer.Start(); err != nil {
		log.Logger.Error("Failed to start UDP server", "error", err)
		return
	}

	if err := udpServer.ConfigureDatabase(fmt.Sprintf("postgres://%s?sslmode=disable", cfg.GetDBAddr())); err != nil {
		log.Logger.Error("Failed to configure database", "error", err)
	}
	log.Logger.Info("Database connection established")
	go udpServer.Listen()
	log.Logger.Info("UDP Server Listening")
	go wsServer.Start()
	go wsServer.Run()
	log.Logger.Info("WebSocket Server Listening")

	sbh := app.NewServerboundPacketsHandler(
		udpServer.Devices(),
		udpServer.StatusHandler(),
		udpServer.Dispatcher(),
		device.NewDeviceRepositoryImpl(udpServer.Pool()),
		device.NewDeviceStatusHistoryRepositoryImpl(udpServer.Pool()),
	)
	sbh.RegisterHandlers()
	log.Logger.Info("Packet handlers registered")

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, os.Kill)
	<-signalChan
	log.Logger.Info("Shutdown signal received")
}
