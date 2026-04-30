package models

import (
	"time"
)

// Order представляет заказ в системе
type Order struct {
	OrderID                 uint       `gorm:"column:order_id;primaryKey;autoIncrement" json:"order_id"`
	CustomerName            string     `gorm:"column:customer_name;type:varchar(100);not null" json:"customer_name"`
	TelegramContact         *string    `gorm:"column:telegram_contact;type:varchar(100)" json:"telegram_contact,omitempty"`
	Phone                   *string    `gorm:"column:phone;type:varchar(30)" json:"phone,omitempty"`
	CreatedAt               *time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at,omitempty"`
	DesiredDate             *time.Time `gorm:"column:desired_date" json:"desired_date,omitempty"`
	IsClosed                bool       `gorm:"column:is_closed;default:false;not null" json:"is_closed"`
	Comments                *string    `gorm:"column:comments;type:text" json:"comments,omitempty"`
	DeliveryTypeID          *int       `gorm:"column:delivery_type_id" json:"delivery_type_id,omitempty"`
	IsPaid                  bool       `gorm:"column:is_paid;default:false;not null" json:"is_paid"`
	BusinessStatusID        int        `gorm:"column:business_status_id;not null" json:"business_status_id"`
	BusinessStatusChangedAt *time.Time `gorm:"column:business_status_changed_at;default:now()" json:"business_status_changed_at,omitempty"`
	UpdatedAt               *time.Time `gorm:"column:updated_at;default:now()" json:"updated_at,omitempty"`
	DataSource              *string    `gorm:"column:data_source;type:varchar(50);default:'system'" json:"data_source,omitempty"`
	DeletedAt               *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
	Status                  string     `gorm:"-" json:"status"`
}

// TableName возвращает имя таблицы для GORM
func (Order) TableName() string {
	return "yogood_tst.orders"
}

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
