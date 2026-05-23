package object

import (
	"time"

	"gorm.io/gorm"
)

type Note struct {
	ID        string         `gorm:"primaryKey" json:"id"`
	UserID    string         `gorm:"not null;index" json:"user_id"`
	Title     string         `gorm:"not null" json:"title"`
	Content   string         `gorm:"not null;default:''" json:"content"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Tags      []Tag          `gorm:"many2many:note_tags" json:"tags,omitempty"`
}

type Tag struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	UserID    string    `gorm:"not null;uniqueIndex:idx_user_name" json:"user_id"`
	Name      string    `gorm:"not null;uniqueIndex:idx_user_name" json:"name"`
	Color     string    `gorm:"not null;default:#3B82F6" json:"color"`
	CreatedAt time.Time `json:"created_at"`
}
