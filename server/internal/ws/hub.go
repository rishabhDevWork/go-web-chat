package ws

type Room struct {
	Id      string             `json:"id"`
	Name    string             `json:"name"`
	Clients map[string]*Client `json:"clients"`
}

type Hub struct {
	Rooms      map[string]*Room
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan *Message
}

func NewHub() *Hub {
	return &Hub{
		Rooms:      make(map[string]*Room),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan *Message, 5),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case cl := <-h.Register:
			_, ok := h.Rooms[cl.RoomId]
			if ok {
				room := h.Rooms[cl.RoomId]

				_, ok := room.Clients[cl.Id]
				if !ok {
					room.Clients[cl.Id] = cl
				}
			}

		case cl := <-h.Unregister:
			room, ok := h.Rooms[cl.RoomId]
			if ok {
				_, ok := room.Clients[cl.Id]
				if ok {
					if len(room.Clients) != 0 {
						h.Broadcast <- &Message{
							Content:  "user left the chat",
							RoomId:   cl.RoomId,
							Username: cl.Username,
						}
					}

					delete(room.Clients, cl.Id)
					close(cl.Message)
				}
			}

		case msg := <-h.Broadcast:
			room, ok := h.Rooms[msg.RoomId]
			if ok {
				for _, client := range room.Clients {
					client.Message <- msg
				}
			}
		}
	}
}
