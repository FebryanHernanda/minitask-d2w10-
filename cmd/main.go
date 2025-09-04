package main

import (
	"log"

	"github.com/FebryanHernanda/minitask-d2w10/internal/configs"
	"github.com/FebryanHernanda/minitask-d2w10/internal/routers"
)

func main() {
	db, err := configs.InitDB()
	if err != nil {
		log.Fatal("DB init failed:", err)
	}
	defer db.Close()

	r := routers.SetupRouter(db)

	r.Run(":8080")
}
