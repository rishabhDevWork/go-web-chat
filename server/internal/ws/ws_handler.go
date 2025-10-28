package ws

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type Handler struct {
	hub *Hub
}

func NewHandler(h *Hub) *Handler {
	return &Handler{
		hub: h,
	}
}

type CreateRoomReq struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type RoomsRes struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type ClientsRes struct {
	Id       string `json:"id"`
	Username string `json:"username"`
}

func ResponseWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"message:": message})
}

func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req CreateRoomReq
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		ResponseWithError(w, http.StatusBadRequest, err.Error())
	}

	h.hub.Rooms[req.Id] = &Room{
		Id:      req.Id,
		Name:    req.Name,
		Clients: make(map[string]*Client),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(req)
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (h *Handler) JoinRoom(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		ResponseWithError(w, http.StatusBadRequest, err.Error())
	}

	vars := mux.Vars(r)
	roomId := vars["roomId"]
	clientId := r.URL.Query().Get("userId")
	userName := r.URL.Query().Get("username")

	cl := &Client{
		Conn:     conn,
		Message:  make(chan *Message, 10),
		RoomId:   roomId,
		Id:       clientId,
		Username: userName,
	}

	msg := &Message{
		Content:  "A user has joined the room",
		RoomId:   roomId,
		Username: userName,
	}

	// Register the client through register channel
	h.hub.Register <- cl

	// Broadcast that message
	h.hub.Broadcast <- msg

	// writeMessage()
	go cl.writeMessage()

	// readMessage()
	cl.readMessage(h.hub)
}

func (h *Handler) GetRooms(w http.ResponseWriter, r *http.Request) {
	rooms := []RoomsRes{}

	for _, room := range h.hub.Rooms {
		rooms = append(rooms, RoomsRes{
			Id:   room.Id,
			Name: room.Name,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rooms)
}

func (h *Handler) GetClients(w http.ResponseWriter, r *http.Request) {
	clients := []ClientsRes{}
	vars := mux.Vars(r)
	roomId := vars["roomId"]

	room, ok := h.hub.Rooms[roomId]
	if !ok {
		clients = []ClientsRes{}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(clients)
	}

	for _, cl := range h.hub.Rooms[room.Id].Clients {
		clients = append(clients, ClientsRes{
			Id:       cl.Id,
			Username: cl.Username,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clients)
}
