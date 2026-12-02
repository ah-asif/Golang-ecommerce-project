package review

import (
	middleware "ecommerce/rest/middlewares"
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux,
	manager *middleware.Manager,
) {

	mux.Handle(
		"GET /reviews",
		manager.With(
			http.HandlerFunc(h.GetReviews),
		),
	)

	mux.Handle(
		"POST /reviews",
		manager.With(
			http.HandlerFunc(h.CreateReview),
			h.middlewares.AuthenticateJWT,
		),
	)

	mux.Handle(
		"GET /reviews/{reviewID}",
		manager.With(
			http.HandlerFunc(h.GetReview),
		),
	)

	mux.Handle(
		"PUT /reviews/{reviewID}",
		manager.With(
			http.HandlerFunc(h.UpdateReview),
			h.middlewares.AuthenticateJWT,
		),
	)

	mux.Handle(
		"DELETE /reviews/{reviewID}",
		manager.With(
			http.HandlerFunc(h.DeleteReview),
			h.middlewares.AuthenticateJWT,
		),
	)

}
