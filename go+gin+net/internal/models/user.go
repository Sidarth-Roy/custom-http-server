package models

import "time"

// User is the database model for a user. ID is a string primary key
// to keep compatibility with earlier DTOs used by handlers.
type User struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
