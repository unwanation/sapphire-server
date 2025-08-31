package db

import (
	"gorm.io/gorm"
)

type Character struct {
	gorm.Model
	Name        string
	Description string
	Chats       []*Chat `gorm:"many2many:character_chats;"`
}

type Chat struct {
	gorm.Model
	Title           string
	Messages        []Message
	UserCharacterID uint
	UserCharacter   Character
	Characters      []*Character `gorm:"many2many:character_chats;"`
}

type CharacterChat struct {
	CharacterID uint `gorm:"primaryKey"`
	ChatID      uint `gorm:"primaryKey"`
}

type Message struct {
	gorm.Model
	ChatID   uint
	AuthorID uint
	Author   Character
	Text     string
}
