package product

import "ecommerce/domain"

func (svc *service) GetByID(id int) (*domain.Product, error) {
	return svc.productRepo.GetByID(id)
}
