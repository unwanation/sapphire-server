package handlers

import (
	"io"
	"net/http"
	"sapphire-server/db"
	"sapphire-server/services"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ChatInput struct {
	Title         string `json:"title" binding:"required"`
	UserCharacter uint   `json:"user_character_id" binding:"required"`
	CharacterIDs  []uint `json:"character_ids"`
}

type MessageInput struct {
	Text     string `json:"text" binding:"required"`
	AuthorID uint   `json:"author_id" binding:"required"`
	Model    string `json:"model"`
}

func CreateChat(c *gin.Context) {
	var input ChatInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var characters []*db.Character
	for _, id := range input.CharacterIDs {
		var character db.Character
		if err := db.DB.First(&character, id).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid character ID"})
			return
		}
		characters = append(characters, &character)
	}

	chat := db.Chat{
		Title:           input.Title,
		UserCharacterID: input.UserCharacter,
		Characters:      characters,
	}

	if err := db.DB.Create(&chat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, chat)
}

func GetChat(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var chat db.Chat
	result := db.DB.Preload("Messages").Preload("UserCharacter").Preload("Characters").First(&chat, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
		return
	}

	c.JSON(http.StatusOK, chat)
}

func UpdateChat(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var input struct {
		Title        string `json:"title"`
		CharacterIDs []uint `json:"character_ids"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var chat db.Chat
	if err := db.DB.First(&chat, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
		return
	}

	tx := db.DB.Begin()

	if input.Title != "" {
		chat.Title = input.Title
	}

	if input.CharacterIDs != nil {
		var characters []*db.Character
		for _, charID := range input.CharacterIDs {
			var character db.Character
			if err := tx.First(&character, charID).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid character ID"})
				return
			}
			characters = append(characters, &character)
		}
		if err := tx.Model(&chat).Association("Characters").Replace(characters); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	if err := tx.Save(&chat).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, chat)
}

func DeleteChat(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	result := db.DB.Delete(&db.Chat{}, id)
	if result.Error != nil || result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
		return
	}

	c.Status(http.StatusNoContent)
}

func ListChats(c *gin.Context) {
	var chats []db.Chat
	result := db.DB.Preload("UserCharacter").Preload("Characters").Find(&chats)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, chats)
}

func AddMessage(c *gin.Context) {
	chatID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
		return
	}

	var input MessageInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx := db.DB.Begin()

	var chat db.Chat
	if err := tx.Preload("Characters").Preload("Messages").First(&chat, chatID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
		return
	}

	if err := tx.First(&db.Character{}, input.AuthorID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid author ID"})
		return
	}

	message := db.Message{
		ChatID:   uint(chatID),
		AuthorID: input.AuthorID,
		Text:     input.Text,
	}

	if err := tx.Create(&message).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	model := input.Model
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	systemPrompt, err := services.PopulateSystemPrompt(&chat, "systemprompt.txt")
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to prepare system prompt"})
		return
	}

	history := services.ToOpenAIHistory(&chat)

	responseCh := make(chan string)
	var responseBuilder strings.Builder

	go func() {
		services.GetChatCompletion(responseCh, history, systemPrompt, model)
		close(responseCh)
	}()

	c.Stream(func(w io.Writer) bool {
		for chunk := range responseCh {
			responseBuilder.WriteString(chunk)
			c.SSEvent("message", gin.H{
				"text":    chunk,
				"is_ai":   true,
				"chat_id": chatID,
			})
			return true
		}
		return false
	})

	responseText := responseBuilder.String()
	if responseText != "" {
		aiMessage := db.Message{
			ChatID:   uint(chatID),
			AuthorID: chat.Characters[0].ID,
			Text:     responseText,
		}
		if err := tx.Create(&aiMessage).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save AI response"})
			return
		}
	}

	tx.Commit()
}

func GetMessages(c *gin.Context) {
	chatID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
		return
	}

	var messages []db.Message
	result := db.DB.Where("chat_id = ?", chatID).Preload("Author").Find(&messages)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, messages)
}
