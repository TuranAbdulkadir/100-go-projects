package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Message represents a chat message
type Message struct {
	Type      string    `json:"type"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	Room      string    `json:"room"`
	Timestamp time.Time `json:"timestamp"`
}

// Client represents a connected websocket client
type Client struct {
	Conn     *websocket.Conn
	Username string
	Room     string
	Send     chan Message
}

// Hub manages all clients and rooms
type Hub struct {
	Clients    map[*Client]bool
	Rooms      map[string]map[*Client]bool
	Broadcast  chan Message
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

// NewHub creates a new hub
func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Client]bool),
		Rooms:      make(map[string]map[*Client]bool),
		Broadcast:  make(chan Message),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client] = true
			if _, ok := h.Rooms[client.Room]; !ok {
				h.Rooms[client.Room] = make(map[*Client]bool)
			}
			h.Rooms[client.Room][client] = true
			h.mu.Unlock()

			// Notify room about new user
			h.Broadcast <- Message{
				Type:      "system",
				Content:   fmt.Sprintf("%s joined the room", client.Username),
				Room:      client.Room,
				Timestamp: time.Now(),
			}

			log.Printf("✅ %s joined room %s", client.Username, client.Room)

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				if room, ok := h.Rooms[client.Room]; ok {
					delete(room, client)
				}
				close(client.Send)
			}
			h.mu.Unlock()

			// Notify room about user leaving
			h.Broadcast <- Message{
				Type:      "system",
				Content:   fmt.Sprintf("%s left the room", client.Username),
				Room:      client.Room,
				Timestamp: time.Now(),
			}

			log.Printf("👋 %s left room %s", client.Username, client.Room)

		case message := <-h.Broadcast:
			h.mu.RLock()
			if room, ok := h.Rooms[message.Room]; ok {
				for client := range room {
					select {
					case client.Send <- message:
					default:
						close(client.Send)
						delete(h.Clients, client)
						delete(room, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// GetRoomUsers returns users in a room
func (h *Hub) GetRoomUsers(room string) []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := []string{}
	if r, ok := h.Rooms[room]; ok {
		for client := range r {
			users = append(users, client.Username)
		}
	}
	return users
}

// GetStats returns hub statistics
func (h *Hub) GetStats() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	rooms := make(map[string]int)
	for name, clients := range h.Rooms {
		rooms[name] = len(clients)
	}

	return map[string]interface{}{
		"total_clients": len(h.Clients),
		"total_rooms":   len(h.Rooms),
		"rooms":         rooms,
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Server handles HTTP requests
type Server struct {
	hub *Hub
}

// NewServer creates a new server
func NewServer(hub *Hub) *Server {
	return &Server{hub: hub}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/ws":
		s.handleWebSocket(w, r)
	case path == "/api/stats":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.hub.GetStats())
	case path == "/api/rooms":
		w.Header().Set("Content-Type", "application/json")
		s.hub.mu.RLock()
		rooms := make([]string, 0, len(s.hub.Rooms))
		for name := range s.hub.Rooms {
			rooms = append(rooms, name)
		}
		s.hub.mu.RUnlock()
		json.NewEncoder(w).Encode(rooms)
	case path == "" || path == "/":
		s.serveHome(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	room := r.URL.Query().Get("room")

	if username == "" {
		username = fmt.Sprintf("User%d", time.Now().UnixNano()%10000)
	}
	if room == "" {
		room = "general"
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &Client{
		Conn:     conn,
		Username: username,
		Room:     room,
		Send:     make(chan Message, 256),
	}

	s.hub.Register <- client

	// Send room users list
	users := s.hub.GetRoomUsers(room)
	client.Send <- Message{
		Type:    "users",
		Content: strings.Join(users, ","),
		Room:    room,
	}

	go s.writePump(client)
	go s.readPump(client)
}

func (s *Server) readPump(client *Client) {
	defer func() {
		s.hub.Unregister <- client
		client.Conn.Close()
	}()

	for {
		_, data, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		msg.Username = client.Username
		msg.Room = client.Room
		msg.Timestamp = time.Now()
		msg.Type = "message"

		s.hub.Broadcast <- msg
	}
}

func (s *Server) writePump(client *Client) {
	defer client.Conn.Close()

	for msg := range client.Send {
		data, err := json.Marshal(msg)
		if err != nil {
			continue
		}

		if err := client.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
			break
		}
	}
}

func (s *Server) serveHome(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Go WebSocket Chat</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body { font-family: Arial, sans-serif; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); min-height: 100vh; display: flex; justify-content: center; align-items: center; }
        .container { background: white; border-radius: 10px; box-shadow: 0 10px 40px rgba(0,0,0,0.3); width: 500px; max-height: 80vh; display: flex; flex-direction: column; }
        .header { background: #667eea; color: white; padding: 20px; border-radius: 10px 10px 0 0; }
        .header h1 { font-size: 24px; }
        .header input { margin-top: 10px; padding: 8px; border: none; border-radius: 5px; }
        .header button { padding: 8px 15px; background: #764ba2; color: white; border: none; border-radius: 5px; cursor: pointer; }
        #messages { flex: 1; overflow-y: auto; padding: 20px; max-height: 400px; }
        .message { margin: 10px 0; padding: 10px; background: #f0f0f0; border-radius: 10px; }
        .message.system { background: #fff3cd; font-style: italic; }
        .message .username { font-weight: bold; color: #667eea; }
        .message .time { font-size: 11px; color: #999; }
        .input-area { padding: 15px; border-top: 1px solid #eee; display: flex; gap: 10px; }
        .input-area input { flex: 1; padding: 12px; border: 1px solid #ddd; border-radius: 25px; }
        .input-area button { padding: 12px 25px; background: #667eea; color: white; border: none; border-radius: 25px; cursor: pointer; }
        .users { font-size: 12px; color: #ccc; margin-top: 5px; }
        #status { font-size: 12px; color: #2ecc71; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>💬 Go WebSocket Chat</h1>
            <div id="login">
                <input type="text" id="username" placeholder="Username">
                <input type="text" id="room" placeholder="Room" value="general">
                <button onclick="connect()">Join</button>
            </div>
            <div id="status"></div>
            <div class="users" id="users"></div>
        </div>
        <div id="messages"></div>
        <div class="input-area">
            <input type="text" id="input" placeholder="Type a message..." onkeypress="if(event.key==='Enter')send()">
            <button onclick="send()">Send</button>
        </div>
    </div>
    <script>
        let ws;
        let username = '';
        
        function connect() {
            username = document.getElementById('username').value || 'User' + Math.floor(Math.random()*1000);
            const room = document.getElementById('room').value || 'general';
            ws = new WebSocket('ws://' + location.host + '/ws?username=' + encodeURIComponent(username) + '&room=' + encodeURIComponent(room));
            
            ws.onopen = () => {
                document.getElementById('status').textContent = '🟢 Connected as ' + username;
                document.getElementById('login').style.display = 'none';
            };
            
            ws.onmessage = (e) => {
                const msg = JSON.parse(e.data);
                const div = document.createElement('div');
                div.className = 'message' + (msg.type === 'system' ? ' system' : '');
                
                if (msg.type === 'users') {
                    document.getElementById('users').textContent = 'Users: ' + msg.content;
                    return;
                }
                
                if (msg.type === 'system') {
                    div.textContent = msg.content;
                } else {
                    div.innerHTML = '<span class="username">' + msg.username + '</span> ' + msg.content + 
                        '<div class="time">' + new Date(msg.timestamp).toLocaleTimeString() + '</div>';
                }
                document.getElementById('messages').appendChild(div);
                document.getElementById('messages').scrollTop = document.getElementById('messages').scrollHeight;
            };
            
            ws.onclose = () => {
                document.getElementById('status').textContent = '🔴 Disconnected';
            };
        }
        
        function send() {
            const input = document.getElementById('input');
            if (input.value && ws && ws.readyState === WebSocket.OPEN) {
                ws.send(JSON.stringify({content: input.value}));
                input.value = '';
            }
        }
    </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func main() {
	hub := NewHub()
	go hub.Run()

	server := NewServer(hub)

	addr := ":8080"
	fmt.Println("💬 Go WebSocket Chat")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   WS   /ws?username=X&room=Y - WebSocket connection")
	fmt.Println("   GET  /api/stats             - Server stats")
	fmt.Println("   GET  /api/rooms             - List rooms")
	fmt.Println()
	fmt.Println("🖥️  Open http://localhost:8080 in browser")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
