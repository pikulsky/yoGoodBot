package product

import "02_yo_good/02_tgbot_interfaces/internal/models"

// ProductRepository интерфейс для работы со справочником продуктов
type ProductRepository interface {
	// FindByName ищет продукт по имени (без учета регистра)
	FindByName(name string) (*models.Product, error)
}
