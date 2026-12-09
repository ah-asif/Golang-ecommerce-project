package product

import "ecommerce/domain"

func (svc *service) Update(product domain.Product) (*domain.Product, error) {
	return svc.productRepo.Update(int(product.ID), product)
}
