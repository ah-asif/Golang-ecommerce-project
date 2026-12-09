package product

import (
	"ecommerce/domain"
	productHandler "ecommerce/rest/handlers/product"
)

type Service interface {
	productHandler.Service // Embed the Service interface from the productHandler package
}

// Product repository pattern interface
type ProductRepo interface {
	Create(product domain.Product) (*domain.Product, error)
	GetAll() ([]*domain.Product, error)
	GetByID(id int) (*domain.Product, error)
	Update(id int, updatedProduct domain.Product) (*domain.Product, error)
	Delete(id int) (*domain.Product, error)
}
