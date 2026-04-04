package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"os/signal"
	"time"

	device "estacionamiento-backend/internal/domain/device"
	protocol "estacionamiento-backend/internal/domain/protocol"
)

type User struct {
	Username string
	Password string
	Status   device.Status
}

func main() {
	rand.Seed(time.Now().UnixNano())

	users := []User{
		{"will", "asd1234", device.UNKNOWN},
		{"6867795417fff293c64ea8477460a671", "-tPYLhNofUxMaq-Y15QE6BzzKnjwgKU2MGaBxTNm7Tw", device.UNKNOWN},
	}

	var port string
	fmt.Printf("Enter server address (host:port): ")
	_, _ = fmt.Scanln(&port)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)

	for i := range users {
		u := &users[i]
		go runUser(ctx, u, port)
	}

	<-signalChan
	log.Println("Interrupt received, shutting down...")
}

func runUser(ctx context.Context, user *User, addr string) {
	conn, err := net.Dial("udp", addr)
	if err != nil {
		log.Printf("[%s] Failed to connect: %v\n", user.Username, err)
		return
	}
	defer conn.Close()

	start := time.Now()
	sendHandshake(conn, start)
	if !authenticate(conn, user) {
		log.Printf("[%s] Authentication failed\n", user.Username)
		return
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// 50% chance de cambiar el estado
			if rand.Intn(2) == 0 {
				if user.Status == device.FREE {
					user.Status = device.OCCUPIED
				} else {
					user.Status = device.FREE
				}
			}
			sendStatusUpdate(conn, user)
		}
	}
}

func sendHandshake(conn net.Conn, start time.Time) {
	packet := &protocol.ServerboundHandshake{Timestamp: start}
	frame, err := packet.Encode()
	if err != nil {
		log.Fatalln("Failed to encode handshake:", err)
	}
	if _, err := conn.Write(frame); err != nil {
		log.Fatalln("Failed to send handshake:", err)
	}
}

func authenticate(conn net.Conn, user *User) bool {
	packet := &protocol.ServerboundAuthenticationRequest{
		ClientUID: user.Username,
		Token:     user.Password,
	}
	frame, err := packet.Encode()
	if err != nil {
		log.Fatalln("Failed to encode authentication:", err)
	}
	if _, err := conn.Write(frame); err != nil {
		log.Fatalln("Failed to send authentication:", err)
	}
	// Suponemos que el servidor responde y autenticación es exitosa
	// En prototipo no hacemos parseo real de la respuesta
	user.Status = device.FREE
	return true
}

func sendStatusUpdate(conn net.Conn, user *User) {
	update := &protocol.ServerboundSlotStatusUpdate{
		Status: byte(user.Status),
	}
	frame, err := update.Encode()
	if err != nil {
		log.Printf("[%s] Failed to encode status update: %v\n", user.Username, err)
		return
	}
	if _, err := conn.Write(frame); err != nil {
		log.Printf("[%s] Failed to send status update: %v\n", user.Username, err)
	}
	log.Printf("[%s] Sent status update: %v\n", user.Username, user.Status)
}
