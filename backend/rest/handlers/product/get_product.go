package product

import (
	"ecommerce/util"
	"net/http"
	"strconv"
)

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("productID")

	pId, err := strconv.Atoi(productID)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Please give me a valid product id")
		return
	}

	product, err := h.productRepo.GetByID(pId)
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Error fetching product")
		return
	}

	if product == nil {
		util.SendError(w, http.StatusNotFound, "Data Not Found!")
		return
	}

	util.SendData(w, http.StatusOK, product)
}
