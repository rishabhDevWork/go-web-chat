package router

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rishabhdevwork/go-web-chat/internal/user"
)

func InitRouter(userHandler *user.Handler) {
	router := mux.NewRouter()

	router.HandleFunc("/chat/signup", userHandler.CreateUser).Methods("POST")
	router.HandleFunc("/chat/login", userHandler.Login).Methods("POST")

	port := ":8080"

	log.Println("Go-Chat router running at port", port)
	err := http.ListenAndServe(port, router)
	if err != nil {
		log.Fatal(err)
	}
}
