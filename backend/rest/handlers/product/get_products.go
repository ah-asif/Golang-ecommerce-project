package product

import (
	"ecommerce/util"
	"net/http"
)

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {

	products, err := h.productRepo.GetAll()
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Error fetching products")
		return
	}
	util.SendData(w, http.StatusOK, products)
}
