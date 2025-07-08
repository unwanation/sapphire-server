package main

import (
	"github.com/gin-gonic/gin"
	"sapphire-server/config"
)

func main() {
	config.LoadEnv()

	server := gin.Default()
	_ = server.Group("/api")

	if err := server.Run(":8080"); err != nil {
		panic(err)
	}
}
