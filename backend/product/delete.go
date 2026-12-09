package product

import "ecommerce/domain"

func (svc *service) Delete(id int) (*domain.Product, error) {
	return svc.productRepo.Delete(id)
}
