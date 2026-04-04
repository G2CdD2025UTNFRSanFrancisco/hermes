package main

import (
	"context"
	appdev "estacionamiento-backend/internal/app/device"
	"estacionamiento-backend/internal/config"
	device "estacionamiento-backend/internal/infra/device"
	eventbus "estacionamiento-backend/internal/infra/network/rabbitmq"
	"estacionamiento-backend/internal/infra/network/udp"
	"estacionamiento-backend/internal/log"
	"fmt"
	"os"
	"os/signal"
	"sync"
)

func main() {
	cfg := config.LoadConfig()
	wg := &sync.WaitGroup{}
	udpServer, _, _ := udp.NewServer(fmt.Sprintf(":%s", cfg.UDPPort), context.Background(), wg)

	if err := udpServer.Start(); err != nil {
		log.Logger.Error("Failed to start UDP server", "error", err)
		return
	}
	if err := udpServer.ConfigureDatabase(fmt.Sprintf("postgres://%s?sslmode=disable", cfg.GetDBAddr())); err != nil {
		log.Logger.Error("Failed to configure database", "error", err)
	}
	log.Logger.Info("Database connection established")
	udpServer.StatusHandler().SetRoutingKey(cfg.RabbitMQStatusRouteKey)
	rabbitBus, err := eventbus.NewEventBus(cfg.RabbitMQURL, cfg.RabbitMQStatusExchange)
	if err != nil {
		log.Logger.Warn("RabbitMQ event bus disabled", "error", err)
	} else {
		udpServer.SetEventBus(rabbitBus)
		defer func() {
			if closeErr := rabbitBus.Close(); closeErr != nil {
				log.Logger.Warn("Failed to close RabbitMQ event bus", "error", closeErr)
			}
		}()
		log.Logger.Info("RabbitMQ event bus enabled", "exchange", cfg.RabbitMQStatusExchange, "routing_key", cfg.RabbitMQStatusRouteKey)
	}
	go udpServer.Listen()
	log.Logger.Info("UDP Server Listening")
	deviceRepository := device.NewDeviceRepositoryImpl(udpServer.Pool())
	sbh := appdev.NewServerboundPacketsHandler(
		udpServer.Devices(),
		udpServer.StatusHandler(),
		udpServer.Dispatcher(),
		deviceRepository,
	)
	sbh.RegisterHandlers()
	log.Logger.Info("Packet handlers registered")

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, os.Kill)
	<-signalChan
	log.Logger.Info("Shutdown signal received")
}
