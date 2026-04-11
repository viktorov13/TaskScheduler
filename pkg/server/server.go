package server

import (
	"log"
	"net/http"
	"os"
	"todo/pkg/api"
	"todo/pkg/db"
)

func Run() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init(dbFile)
	if err != nil {
		log.Fatal(err)
	}
	defer db.DB.Close()
	api.Init()

	webDir := "web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	log.Println("Server started on port:", port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
