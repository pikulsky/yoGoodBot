package order

import (
	"02_yo_good/02_tgbot_interfaces/internal/models"
)

// OrderRepository интерфейс для работы с заказами
type OrderRepository interface {
	Create(order *models.Order) error
	GetByID(id int64) (*models.Order, error)
	GetByChatID(chatID int64) ([]*models.Order, error)
	UpdateStatus(id int64, status string) error
}

// InMemoryOrderRepository реализация репозитория в памяти (для тестирования)
type InMemoryOrderRepository struct {
	orders []*models.Order
	nextID int64
}

func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders: make([]*models.Order, 0),
		nextID: 1,
	}
}

func (r *InMemoryOrderRepository) Create(order *models.Order) error {
	order.ID = r.nextID
	r.nextID++
	r.orders = append(r.orders, order)
	return nil
}

func (r *InMemoryOrderRepository) GetByID(id int64) (*models.Order, error) {
	for _, order := range r.orders {
		if order.ID == id {
			return order, nil
		}
	}
	return nil, nil // или ошибку, если не найден
}

func (r *InMemoryOrderRepository) GetByChatID(chatID int64) ([]*models.Order, error) {
	var result []*models.Order
	for _, order := range r.orders {
		if order.ChatID == chatID {
			result = append(result, order)
		}
	}
	return result, nil
}

func (r *InMemoryOrderRepository) UpdateStatus(id int64, status string) error {
	for _, order := range r.orders {
		if order.ID == id {
			order.Status = status
			return nil
		}
	}
	return nil // или ошибку, если не найден
}