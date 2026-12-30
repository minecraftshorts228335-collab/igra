package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

type clientConn struct {
	conn *websocket.Conn
	mu   sync.Mutex
	role string
}

type roomHub struct {
	clients map[*clientConn]bool
}

var (
	mu    sync.RWMutex
	rooms = make(map[string]*roomHub)

	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

func getOrCreateRoom(code string) *roomHub {
	mu.Lock()
	defer mu.Unlock()
	hub, ok := rooms[code]
	if !ok {
		hub = &roomHub{clients: make(map[*clientConn]bool)}
		rooms[code] = hub
	}
	return hub
}

func broadcastToRoom(code string, sender *clientConn, payload []byte) {
	mu.RLock()
	hub, ok := rooms[code]
	if !ok {
		mu.RUnlock()
		return
	}
	targets := make([]*clientConn, 0, len(hub.clients))
	for c := range hub.clients {
		if c != sender {
			targets = append(targets, c)
		}
	}
	mu.RUnlock()

	for _, c := range targets {
		c.mu.Lock()
		err := c.conn.WriteMessage(websocket.TextMessage, payload)
		c.mu.Unlock()
		if err != nil {
			c.conn.Close()
		}
	}
}

func handleWS(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("room")))
	if code == "" {
		code = "DEFAULT"
	}
	role := r.URL.Query().Get("role")
	if role == "" {
		role = "guest"
	}

	wsConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	client := &clientConn{conn: wsConn, role: role}
	hub := getOrCreateRoom(code)

	mu.Lock()
	hub.clients[client] = true
	mu.Unlock()

	defer func() {
		mu.Lock()
		delete(hub.clients, client)
		empty := len(hub.clients) == 0
		if empty {
			delete(rooms, code)
		}
		mu.Unlock()

		wsConn.Close()

		leaveMsg, _ := json.Marshal(map[string]any{
			"type": "leave",
			"room": code,
			"role": role,
		})
		broadcastToRoom(code, nil, leaveMsg)
	}()

	for {
		_, msg, err := wsConn.ReadMessage()
		if err != nil {
			break
		}
		broadcastToRoom(code, client, msg)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/ws", handleWS)
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	staticDir := "public"
	if _, err := os.Stat("index.html"); err == nil {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" || r.URL.Path == "/index.html" {
				http.ServeFile(w, r, "index.html")
				return
			}
			http.NotFound(w, r)
		})
	} else if _, err := os.Stat(staticDir); err == nil {
		http.Handle("/", http.FileServer(http.Dir(staticDir)))
	}

	log.Printf("Server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
