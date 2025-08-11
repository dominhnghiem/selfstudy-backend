package main

import (
	"log"
	"os"

	cfg "github.com/dominhnghiem/selfstudy-project/backend/internal/config"
	"github.com/dominhnghiem/selfstudy-project/backend/internal/database"
)

func main() {
	c := cfg.Load()
	db := database.Connect(c.DBURL)

	dir := "up"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}

	if err := database.RunMigrations(db, dir); err != nil {
		log.Fatal(err)
	}
	log.Println("migrations:", dir, "OK")
}
