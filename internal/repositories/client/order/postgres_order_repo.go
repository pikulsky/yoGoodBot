package order

import (
	"02_yo_good/02_tgbot_interfaces/internal/models"
	"errors"
	"strconv"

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

type businessStatus struct {
	BusinessStatusID int    `gorm:"column:business_status_id"`
	Code             string `gorm:"column:code"`
}

func NewPostgresOrderRepository(db *gorm.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

func (r *PostgresOrderRepository) ensureBusinessStatus(code string) (int, error) {
	var status businessStatus
	err := r.db.Table("yogood_tst.business_statuses").Where("code = ?", code).First(&status).Error
	if err == nil {
		return status.BusinessStatusID, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}

	result := r.db.Table("yogood_tst.business_statuses").Create(map[string]interface{}{"code": code})
	if result.Error != nil {
		return 0, result.Error
	}

	err = r.db.Table("yogood_tst.business_statuses").Where("code = ?", code).First(&status).Error
	if err != nil {
		return 0, err
	}
	return status.BusinessStatusID, nil
}

func (r *PostgresOrderRepository) Create(order *models.Order) error {
	if order.BusinessStatusID == 0 {
		statusID, err := r.ensureBusinessStatus("pending")
		if err != nil {
			return err
		}
		order.BusinessStatusID = statusID
	}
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
	phone := strconv.FormatInt(chatID, 10)
	var orders []*models.Order
	err := r.db.Where("phone = ?", phone).Order("created_at DESC").Find(&orders).Error
	return orders, err
}

func (r *PostgresOrderRepository) UpdateStatus(id uint, status string) error {
	statusID, err := r.ensureBusinessStatus(status)
	if err != nil {
		return err
	}
	return r.db.Model(&models.Order{}).Where("order_id = ?", id).Update("business_status_id", statusID).Error
}
