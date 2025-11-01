package ws

import (
	"context"
	"estacionamiento-backend/internal/app/parking"
	"estacionamiento-backend/internal/log"
	"flag"
	"log/slog"
	"net/http"
	"sync"
)

type WebSocketServer struct {
	addr           string
	clients        map[*WebSocketClient]bool
	register       chan *WebSocketClient
	unregister     chan *WebSocketClient
	updates        chan *app.Status
	updatesHandler *app.StatusHandler
	wg             *sync.WaitGroup
	ctx            context.Context
	logger         *slog.Logger
}

func NewWebSocketServer(addr string, updatesHandler *app.StatusHandler, ctx context.Context, wg *sync.WaitGroup) *WebSocketServer {
	return &WebSocketServer{
		addr:           addr,
		clients:        make(map[*WebSocketClient]bool),
		register:       make(chan *WebSocketClient),
		unregister:     make(chan *WebSocketClient),
		updatesHandler: updatesHandler,
		updates:        updatesHandler.Chan(),
		wg:             wg,
		ctx:            ctx,
		logger:         log.Logger.With("component", "ws-server", "addr", addr),
	}
}

func (wss *WebSocketServer) Start() {
	addr := flag.String("addr", wss.addr, "http service address")
	flag.Parse()
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		if err := ServeWebSocket(wss, w, r); err != nil {
			wss.logger.Error("failed to upgrade websocket connection", "error", err)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	wss.logger.Info("Server listening")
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
			statuses := wss.updatesHandler.GetAllStatus()
			go func(client *WebSocketClient, statuses []*app.Status) {
				defer func() { recover() }()
				for _, status := range statuses {
					client.messages <- status
				}
			}(client, statuses)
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
