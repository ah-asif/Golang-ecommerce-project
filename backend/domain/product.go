package domain

// Product domain model or entity
type Product struct {
	ID          int     `json:"id" db:"id"`
	Title       string  `json:"title" db:"title"`
	Price       float64 `json:"price" db:"price"`
	Description string  `json:"description" db:"description"`
	ImgURL      string  `json:"img_url" db:"image_url"`
}
