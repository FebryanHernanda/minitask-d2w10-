package main

import (
	"github.com/FebryanHernanda/minitask-d2w10/internal/configs"
	"github.com/FebryanHernanda/minitask-d2w10/internal/routers"
)

func main() {
	configs.InitDB()
	defer configs.DB.Close()

	r := routers.SetupRouter()

	r.Run(":8080")
}
