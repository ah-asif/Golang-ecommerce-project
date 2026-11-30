package handlers

import (
	"ecommerce/database"
	"ecommerce/util"
	"encoding/json"
	"net/http"
)

type LoginRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	var loginUser database.User
	var loginReq LoginRequest

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&loginReq)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Please give me valid json")
		return
	}

	defer r.Body.Close()

	for _, user := range database.Users() {
		if user.Username == loginReq.Username && user.Password == loginReq.Password {
			loginUser = user
			break
		}
	}

	if loginUser.ID == 0 {
		util.SendError(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	util.SendData(w, loginUser, http.StatusOK)
}
