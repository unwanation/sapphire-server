package main

import (
	"github.com/gin-gonic/gin"
	"log"
	"sapphire-server/config"
	"sapphire-server/db"
	"sapphire-server/handlers"
)

func main() {
	config.LoadEnv()
	db.Init()
	db.Migrate()

	server := gin.Default()
	api := server.Group("/api")
	{
		characters := api.Group("/characters")
		{
			characters.GET("", handlers.ListCharacters)
			characters.POST("", handlers.CreateCharacter)
			characters.GET("/:id", handlers.GetCharacter)
			characters.PUT("/:id", handlers.UpdateCharacter)
			characters.DELETE("/:id", handlers.DeleteCharacter)
		}

		chats := api.Group("/chats")
		{
			chats.GET("", handlers.ListChats)
			chats.POST("", handlers.CreateChat)
			chats.GET("/:id", handlers.GetChat)
			chats.PUT("/:id", handlers.UpdateChat)
			chats.DELETE("/:id", handlers.DeleteChat)
			chats.GET("/:id/messages", handlers.GetMessages)
			chats.POST("/:id/messages", handlers.AddMessage)
		}
	}

	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
