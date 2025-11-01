package ws

import (
	"encoding/json"
	"estacionamiento-backend/internal/app/parking"
	"github.com/gorilla/websocket"
	"net/http"
	"sync"
	"time"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WebSocketClient struct {
	conn      *websocket.Conn
	messages  chan *app.Status
	server    *WebSocketServer
	closeOnce sync.Once
}

func (wsc *WebSocketClient) read() {
	defer func() {
		wsc.server.unregister <- wsc
		wsc.close()
	}()
	wsc.conn.SetReadLimit(maxMessageSize)
	wsc.conn.SetReadDeadline(time.Now().Add(pongWait))
	wsc.conn.SetPongHandler(func(string) error {
		wsc.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	for {
		_, _, err := wsc.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				wsc.server.logger.Warn("unexpected client error", "error", err)
			}
			break
		}
	}
}

func (wsc *WebSocketClient) write() {
	ticker := time.NewTimer(pingPeriod)
	defer func() {
		ticker.Stop()
		wsc.close()
	}()
	for {
		select {
		case message, ok := <-wsc.messages:
			if !ok {
				wsc.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := wsc.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			marshal, err := json.Marshal(message)
			if err != nil {
				continue
			}
			_, err = w.Write(marshal)
			if err != nil {
				return
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			wsc.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := wsc.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (wsc *WebSocketClient) close() {
	wsc.closeOnce.Do(func() {
		if err := wsc.conn.Close(); err != nil {
			wsc.server.logger.Warn("error closing client", "error", err)
		}
		wsc.server.unregister <- wsc
	})
}

func ServeWebSocket(server *WebSocketServer, w http.ResponseWriter, r *http.Request) error {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return err
	}
	client := &WebSocketClient{
		conn:     conn,
		messages: make(chan *app.Status),
		server:   server,
	}
	server.register <- client

	server.wg.Add(2)

	go func() {
		defer server.wg.Done()
		client.write()
	}()
	go func() {
		defer server.wg.Done()
		client.read()
	}()
	return nil
}
