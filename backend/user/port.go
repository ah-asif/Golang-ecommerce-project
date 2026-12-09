package user

import (
	"ecommerce/domain"
	userHandler "ecommerce/rest/handlers/user"
)

type Service interface {
	userHandler.Service // Embed the Service interface from the userHandler package
}

type UserRepo interface {
	Create(user domain.User) (*domain.User, error)
	Find(email, password string) (*domain.User, error)
	//GetByID(userID int) (*domain.User, error)
	//Update(userID int, updatedUser domain.User) (*domain.User, error)
	//Delete(id int) (*domain.User, error)
}
