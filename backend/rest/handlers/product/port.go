package product

import "ecommerce/domain"

type Service interface {
	Create(domain.Product) (*domain.Product, error)
	GetAll() ([]*domain.Product, error)
	GetByID(id int) (*domain.Product, error)
	Update(domain.Product) (*domain.Product, error)
	Delete(id int) (*domain.Product, error)
}
