package product

import "ecommerce/domain"

func (svc *service) GetAll() ([]*domain.Product, error) {
	return svc.productRepo.GetAll()
}
