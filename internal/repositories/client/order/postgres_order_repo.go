package order

import (
	"02_yo_good/02_tgbot_interfaces/internal/models"

	"gorm.io/gorm"
)

// OrderRepository интерфейс для работы с заказами
type OrderRepository interface {
	Create(order *models.Order) error
	GetByID(id uint) (*models.Order, error)
	GetByChatID(chatID int64) ([]*models.Order, error)
	UpdateStatus(id uint, status string) error
}

type PostgresOrderRepository struct {
	db *gorm.DB
}

func NewPostgresOrderRepository(db *gorm.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

func (r *PostgresOrderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *PostgresOrderRepository) GetByID(id uint) (*models.Order, error) {
	var order models.Order
	err := r.db.First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *PostgresOrderRepository) GetByChatID(chatID int64) ([]*models.Order, error) {
	var orders []*models.Order
	err := r.db.Where("chat_id = ?", chatID).Order("created_at DESC").Find(&orders).Error
	return orders, err
}

func (r *PostgresOrderRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&models.Order{}).Where("id = ?", id).Update("status", status).Error
}
