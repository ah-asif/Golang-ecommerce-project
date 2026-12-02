package product

import (
	"ecommerce/database"
	"ecommerce/util"
	"net/http"
	"strconv"
)

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("productID")

	pId, err := strconv.Atoi(productID)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	success := database.DeleteProduct(pId)
	if !success {
		util.SendError(w, http.StatusNotFound, "Product not found")
		return
	}

	util.SendData(w, "Product deleted successfully", http.StatusOK)
}
