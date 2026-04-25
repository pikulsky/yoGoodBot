package models

import (
	"time"
)

// Order представляет заказ в системе
type Order struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ChatID    int64     `gorm:"not null;index" json:"chat_id"`
	Text      string    `gorm:"type:text;not null" json:"text"`
	Status    string    `gorm:"type:varchar(50);default:'pending';index" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName возвращает имя таблицы для GORM
func (Order) TableName() string {
	return "yogood_tst.orders"
}

// OrderStatus представляет возможные статусы заказа
type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusConfirmed OrderStatus = "confirmed"
	StatusCompleted OrderStatus = "completed"
)

// IsValid проверяет валидность статуса
func (s OrderStatus) IsValid() bool {
	switch s {
	case StatusPending, StatusConfirmed, StatusCompleted:
		return true
	default:
		return false
	}
}

// String возвращает строковое представление статуса
func (s OrderStatus) String() string {
	return string(s)
}
