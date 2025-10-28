package router

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rishabhdevwork/go-web-chat/internal/user"
	"github.com/rishabhdevwork/go-web-chat/internal/ws"
)

func InitRouter(userHandler *user.Handler, wsHandler *ws.Handler) {
	router := mux.NewRouter()

	router.HandleFunc("/chat/signup", userHandler.CreateUser).Methods("POST")
	router.HandleFunc("/chat/login", userHandler.Login).Methods("POST")
	router.HandleFunc("/chat/logout", userHandler.Logout).Methods("GET")

	router.HandleFunc("/ws/createRoom", wsHandler.CreateRoom).Methods("POST")
	router.HandleFunc("/ws/joinRoom/{roomId}", wsHandler.JoinRoom).Methods("GET")
	router.HandleFunc("/ws/getRooms", wsHandler.GetRooms).Methods("GET")
	router.HandleFunc("/ws/getClients/{roomId}", wsHandler.GetClients).Methods("GET")

	port := ":8080"

	log.Println("Go-Chat router running at port", port)
	err := http.ListenAndServe(port, router)
	if err != nil {
		log.Fatal(err)
	}
}
