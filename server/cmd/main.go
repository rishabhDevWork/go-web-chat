package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/rishabhdevwork/go-web-chat/db"
	"github.com/rishabhdevwork/go-web-chat/internal/user"
	"github.com/rishabhdevwork/go-web-chat/internal/ws"
	"github.com/rishabhdevwork/go-web-chat/router"
)

type App struct {
}

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("err loading env variables")
	}

	Turso_Token := os.Getenv("TURSO_AUTH_TOKEN")
	Turso_Url := os.Getenv("TURSO_DATABASE_URL")

	dsn := Turso_Url + "?authToken=" + Turso_Token
	dbConn, err := db.OpenDb(dsn)
	if err != nil {
		log.Fatal(err)
	}

	userRep := user.NewRepository(dbConn.GetDb())
	userService := user.NewService(userRep)
	userHandler := user.NewHandler(userService)

	hub := ws.NewHub()
	wsHandler := ws.NewHandler(hub)
	go hub.Run()

	router.InitRouter(userHandler, wsHandler)
}
