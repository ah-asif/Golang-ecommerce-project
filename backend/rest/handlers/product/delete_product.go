package product

import (
	"ecommerce/util"
	"log"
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

	product, err := h.productRepo.Delete(pId)
	if err != nil {
		log.Println("Error deleting product:", err)
		util.SendError(w, http.StatusInternalServerError, "Error deleting product")
		return
	}
	if product == nil {
		log.Println("Product not found:", pId, err)
		util.SendError(w, http.StatusNotFound, "Product not found")
		return
	}

	util.SendData(w, http.StatusOK, "Product deleted successfully")
}
