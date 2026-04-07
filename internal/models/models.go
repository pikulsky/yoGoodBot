package models

import "time"

type ItemDbModel struct{}

type Order struct {
	ID        int64     `json:"id"`
	ChatID    int64     `json:"chat_id"`
	Text      string    `json:"text"`
	Status    string    `json:"status"` // pending, confirmed, completed
	CreatedAt time.Time `json:"created_at"`
}
