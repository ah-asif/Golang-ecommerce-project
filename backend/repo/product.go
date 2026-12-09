package repo

import (
	"ecommerce/domain"
	"ecommerce/product"

	"github.com/jmoiron/sqlx"
)

type ProductRepo interface {
	product.ProductRepo
}

type productRepo struct {
	db     *sqlx.DB
	nextID int
}

// constructor function to create a new instance of ProductRepo
func NewProductRepository(db *sqlx.DB) ProductRepo {
	return &productRepo{
		db: db,
	}

}

func (p *productRepo) Create(product domain.Product) (*domain.Product, error) {
	query := `
		INSERT INTO products (title, price, description, image_url)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	row := p.db.QueryRow(
		query,
		product.Title,
		product.Price,
		product.Description,
		product.ImgURL,
	)
	err := row.Scan(&product.ID)
	if err != nil {
		return nil, err
	}

	return &product, nil

}

func (p *productRepo) GetAll() ([]*domain.Product, error) {

	var productList []*domain.Product

	query := `
		SELECT id, title, price, description, image_url
		FROM products
	`
	err := p.db.Select(&productList, query)
	if err != nil {
		return nil, err
	}
	return productList, nil
}

func (p *productRepo) GetByID(id int) (*domain.Product, error) {

	var product domain.Product

	query := `
		SELECT id, title, price, description, image_url
		FROM products
		WHERE id = $1
	`

	err := p.db.Get(&product, query, id)
	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (p *productRepo) Update(id int, updatedProduct domain.Product) (*domain.Product, error) {
	query := `
		UPDATE products
		SET title = $1, price = $2, description = $3, image_url = $4
		WHERE id = $5
		RETURNING id, title, price, description, image_url
	`

	row := p.db.QueryRow(
		query, updatedProduct.Title,
		updatedProduct.Price,
		updatedProduct.Description,
		updatedProduct.ImgURL,
		id,
	)
	err := row.Err()
	if err != nil {
		return nil, err
	}

	return &updatedProduct, nil
}

func (p *productRepo) Delete(id int) (*domain.Product, error) {

	query := `
		DELETE FROM products
		WHERE id = $1
		RETURNING id, title, price, description, image_url
	`

	var product domain.Product
	_, err := p.db.Exec(query, id)
	if err != nil {
		return nil, err
	}

	return &product, nil
}
