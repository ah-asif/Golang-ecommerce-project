package user

import "ecommerce/domain"

func (svc *service) Find(email, password string) (*domain.User, error) {
	user, err := svc.userRepo.Find(email, password)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, nil
	}

	return user, nil
}
