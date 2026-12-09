package user

import "ecommerce/domain"

func (svc *service) Create(user domain.User) (*domain.User, error) {
	createdUser, err := svc.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	if createdUser == nil {
		return nil, nil
	}

	return createdUser, nil
}
