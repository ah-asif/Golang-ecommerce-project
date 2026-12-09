package user

import (
	"ecommerce/util"
	"encoding/json"
	"net/http"
)

type LoginRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {

	var loginReq LoginRequest

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&loginReq)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Please give me valid json")
		return
	}

	defer r.Body.Close()

	user, err := h.userRepo.Find(loginReq.Email, loginReq.Password)
	if err != nil {
		util.SendError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if user == nil {
		util.SendError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	jwtAccessToken, err := util.CreateJWT(h.cnf.JWTSecretKey, util.Payload{
		Subject:  user.ID,
		Username: user.Username,
		Email:    user.Email,
	})

	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Error creating JWT")
		return
	}

	util.SendData(w, http.StatusOK, jwtAccessToken)
}
