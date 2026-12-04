package user

import (
	"ecommerce/repo"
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
	var loginUser repo.User
	var loginReq LoginRequest

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&loginReq)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Please give me valid json")
		return
	}

	defer r.Body.Close()

	jwtAccessToken, err := util.CreateJWT(h.cnf.JWTSecretKey, util.Payload{
		Subject:  loginUser.ID,
		Username: loginUser.Username,
		Email:    loginUser.Email,
	})

	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Error creating JWT")
		return
	}

	util.SendData(w, http.StatusOK, jwtAccessToken)
}
