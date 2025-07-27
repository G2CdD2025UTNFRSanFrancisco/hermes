package main

import (
	"bufio"
	"context"
	"estacionamiento-backend/internal/protocol"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"time"
)

func main() {
	start := time.Now()
	_, cancel := context.WithCancel(context.Background())
	conn, err := net.Dial("udp", ":8765")
	if err != nil {
		log.Fatalln("Failed to connect to server:", err)
		return
	}
	defer func() {
		cancel()
		if err := conn.Close(); err != nil {
			log.Fatalln("Failed to close connection:", err)
		}
	}()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, os.Kill)

	SendHandshake(conn, start)

	reader := bufio.NewReader(conn)
	buf := make([]byte, 1024)
	for {
		select {
		case <-signalChan:
			log.Println("Interrupt signal received, shutting down...")
			return
		default:
			n, err := reader.Read(buf)
			if err != nil {
				fmt.Println("Error while trying to read: ", err)
				return
			}
			if n == 0 {
				continue
			}
			frame := protocol.Frame(buf[:n])
			if err = frame.Validate(); err != nil {
				log.Printf("Received from server invalid frame: %s\n", err)
				continue
			}
			if frame.UID() == protocol.ClientboundHandshakeUID {
				packet := protocol.ClientboundHandshake{}
				if err := packet.Decode(frame); err != nil {
					log.Printf("Failed to decode client bound handshake packet: %s\n", err)
					continue
				}
				ping := packet.Timestamp.Sub(start).Milliseconds()
				log.Printf("Received client bound handshake packet. (%dms)", ping)
				go SendAuthentication(conn)
				continue
			}

			log.Printf("Received from server frame: %s\n", frame.String())
		}
	}
}

func SendHandshake(conn net.Conn, timestamp time.Time) {
	serverboundHandshake := &protocol.ServerboundHandshake{
		Timestamp: timestamp,
	}
	handshake, err := serverboundHandshake.Encode()
	if err != nil {
		log.Fatalln("Failed to encode handshake packet:", err)
	}

	if _, err := conn.Write(handshake); err != nil {
		log.Fatalln("Failed to write handshake packet:", err)
	}
}

func SendAuthentication(conn net.Conn) {
	var password string
	fmt.Printf("Enter Password: ")
	_, _ = fmt.Scanln(&password)
	fmt.Printf("Password: %s\n", password)
	authenticationRequest := &protocol.ServerboundAuthenticationRequest{
		ClientUID: "will",
		Token:     password,
	}
	frame, err := authenticationRequest.Encode()
	if err != nil {
		log.Fatalln("Failed to encode authentication packet:", err)
	}
	if _, err := conn.Write(frame); err != nil {
		log.Fatalln("Failed to write authentication packet:", err)
	}
}
