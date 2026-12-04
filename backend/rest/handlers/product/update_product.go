package product

import (
	"ecommerce/repo"
	"ecommerce/util"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("productID")

	pId, err := strconv.Atoi(productID)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var newProduct repo.Product
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&newProduct)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	_, err = h.productRepo.Update(int(pId), repo.Product{
		ID:          pId,
		Title:       newProduct.Title,
		Description: newProduct.Description,
		Price:       newProduct.Price,
		ImgURL:      newProduct.ImgURL,
	})

	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Error updating product")
		return
	}

	util.SendData(w, http.StatusCreated, "Product updated successfully")
}
