package product

import (
	"ecommerce/repo"
	"ecommerce/util"
	"encoding/json"
	"fmt"
	"net/http"
)

type ReqCreateProduct struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImgURL      string  `json:"img_url"`
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {

	var newProduct ReqCreateProduct
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)
	if err != nil {
		fmt.Println(err)
		util.SendError(w, http.StatusBadRequest, "Please give me valid json")
		return
	}

	product, err := h.productRepo.Create(repo.Product{
		Title:       newProduct.Title,
		Description: newProduct.Description,
		Price:       newProduct.Price,
		ImgURL:      newProduct.ImgURL,
	})
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Error creating product")
		return
	}

	if product == nil {
		util.SendError(w, http.StatusInternalServerError, "Error creating product")
		return
	}

	util.SendData(w, http.StatusCreated, product)

}
