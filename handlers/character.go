package handlers

import (
	"net/http"
	"sapphire-server/db"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CharacterInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func CreateCharacter(c *gin.Context) {
	var input CharacterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	character := db.Character{
		Name:        input.Name,
		Description: input.Description,
	}

	result := db.DB.Create(&character)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, character)
}

func GetCharacter(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var character db.Character
	result := db.DB.First(&character, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Character not found"})
		return
	}

	c.JSON(http.StatusOK, character)
}

func UpdateCharacter(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var input CharacterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var character db.Character
	result := db.DB.First(&character, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Character not found"})
		return
	}

	character.Name = input.Name
	if input.Description != "" {
		character.Description = input.Description
	}
	db.DB.Save(&character)

	c.JSON(http.StatusOK, character)
}

func DeleteCharacter(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	result := db.DB.Delete(&db.Character{}, id)
	if result.Error != nil || result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Character not found"})
		return
	}

	c.Status(http.StatusNoContent)
}

func ListCharacters(c *gin.Context) {
	var characters []db.Character
	result := db.DB.Find(&characters)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, characters)
}
