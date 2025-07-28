package ws

import (
	"context"
	"estacionamiento-backend/internal/parking"
	"flag"
	"log"
	"net/http"
	"sync"
)

type WebSocketServer struct {
	addr       string
	clients    map[*WebSocketClient]bool
	register   chan *WebSocketClient
	unregister chan *WebSocketClient
	updates    chan *parking.Status
	wg         *sync.WaitGroup
	ctx        context.Context
}

func NewWebSocketServer(addr string, updatesChan chan *parking.Status, ctx context.Context, wg *sync.WaitGroup) *WebSocketServer {
	return &WebSocketServer{
		addr:       addr,
		clients:    make(map[*WebSocketClient]bool),
		register:   make(chan *WebSocketClient),
		unregister: make(chan *WebSocketClient),
		updates:    updatesChan,
		wg:         wg,
		ctx:        ctx,
	}
}

func (wss *WebSocketServer) Start() {
	addr := flag.String("addr", wss.addr, "http service address")
	flag.Parse()
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWebSocket(wss, w, r)
	})
	log.Println("http server listening at", *addr)
	if err := http.ListenAndServe(*addr, nil); err != nil {
		return
	}
}

func (wss *WebSocketServer) Run() {
	wss.wg.Add(1)
	defer wss.Close()
	for {
		select {
		case <-wss.ctx.Done():
			return
		case client := <-wss.register:
			wss.clients[client] = true
		case client := <-wss.unregister:
			if _, ok := wss.clients[client]; ok {
				delete(wss.clients, client)
				close(client.messages)
			}
		case message := <-wss.updates:
			for client := range wss.clients {
				select {
				case client.messages <- message:
				default:
					close(client.messages)
					delete(wss.clients, client)
				}
			}
		}
	}
}

func (wss *WebSocketServer) Close() {
	defer wss.wg.Done()
}
