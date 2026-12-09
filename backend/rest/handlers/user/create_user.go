package user

import (
	"ecommerce/domain"
	"ecommerce/util"
	"encoding/json"
	"net/http"
)

type CreateUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var newUser CreateUserRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&newUser); err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	createdUser, err := h.svc.Create(domain.User{
		Username: newUser.Username,
		Email:    newUser.Email,
		Password: newUser.Password,
		IsAdmin:  newUser.IsAdmin,
	})
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Error creating user")
		return
	}

	util.SendData(w, http.StatusCreated, createdUser)
}
