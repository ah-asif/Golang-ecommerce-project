package product

import (
	"ecommerce/database"
	"ecommerce/util"
	"encoding/json"
	"fmt"
	"net/http"
)

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {

	var newProduct database.Product
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)
	if err != nil {
		fmt.Println(err)
		util.SendError(w, http.StatusBadRequest, "Please give me valid json")
		return
	}

	newProduct = database.StoreProduct(newProduct)

	util.SendData(w, newProduct, http.StatusCreated)

}
