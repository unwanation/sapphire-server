package main

import (
	"github.com/gin-gonic/gin"
	"log"
	"sapphire-server/config"
	"sapphire-server/db"
)

func main() {
	config.LoadEnv()
	db.Init()
	db.Migrate()

	server := gin.Default()
	_ = server.Group("/api")

	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
