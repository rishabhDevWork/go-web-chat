package router

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/justinas/alice"
	"github.com/rishabhdevwork/go-web-chat/internal/user"
	"github.com/rishabhdevwork/go-web-chat/internal/ws"
	"github.com/rishabhdevwork/go-web-chat/utils"
)

func InitRouter(userHandler *user.Handler, wsHandler *ws.Handler) {
	router := mux.NewRouter()

	chain := alice.New(utils.LogginMiddleware)

	router.Handle("/chat/signup", chain.ThenFunc(userHandler.CreateUser)).Methods("POST")
	router.Handle("/chat/login", chain.ThenFunc(userHandler.Login)).Methods("POST")
	router.Handle("/chat/logout", chain.ThenFunc(userHandler.Logout)).Methods("GET")

	router.Handle("/ws/createRoom", chain.ThenFunc(wsHandler.CreateRoom)).Methods("POST")
	router.Handle("/ws/joinRoom/{roomId}", chain.ThenFunc(wsHandler.JoinRoom)).Methods("GET")
	router.Handle("/ws/getRooms", chain.ThenFunc(wsHandler.GetRooms)).Methods("GET")
	router.Handle("/ws/getClients/{roomId}", chain.ThenFunc(wsHandler.GetClients)).Methods("GET")

	port := ":8080"

	log.Println("Go-Chat router running at port", port)
	err := http.ListenAndServe(port, router)
	if err != nil {
		log.Fatal(err)
	}
}
