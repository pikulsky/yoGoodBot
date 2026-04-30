package product

import (
	"02_yo_good/02_tgbot_interfaces/internal/models"

	"gorm.io/gorm"
)

type PostgresProductRepository struct {
	db *gorm.DB
}

func NewPostgresProductRepository(db *gorm.DB) *PostgresProductRepository {
	return &PostgresProductRepository{db: db}
}

// FindByName ищет продукт по имени, игнорируя регистр.
func (r *PostgresProductRepository) FindByName(name string) (*models.Product, error) {
	var product models.Product
	// Используем LOWER для регистронезависимого поиска
	err := r.db.Where("LOWER(name) = LOWER(?)", name).First(&product).Error
	if err != nil {
		// Если точного совпадения нет, ищем частичное вхождение (полезно для сокращений)
		err = r.db.Where("LOWER(name) LIKE LOWER(?)", "%"+name+"%").First(&product).Error
	}
	return &product, err
}
