package repo

type Product struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	ImgURL      string  `json:"img_url"`
}

// Product repository pattern interface
type ProductRepo interface {
	Create(product Product) (*Product, error)
	GetAll() ([]*Product, error)
	GetByID(id int) (*Product, error)
	Update(id int, updatedProduct Product) (*Product, error)
	Delete(id int) (*Product, error)
}

type productRepo struct {
	productList []*Product
	nextID      int
}

// constructor function to create a new instance of ProductRepo
func NewProductRepository() ProductRepo {
	repo := &productRepo{}
	repo.nextID = 1

	generateInitialProducts(repo)

	return repo
}

func (p *productRepo) Create(product Product) (*Product, error) {
	product.ID = p.nextID
	p.nextID++

	newProduct := product
	p.productList = append(p.productList, &newProduct)
	return &newProduct, nil
}

func (p *productRepo) GetAll() ([]*Product, error) {
	return p.productList, nil
}

func (p *productRepo) GetByID(id int) (*Product, error) {
	for _, product := range p.productList {
		if product.ID == id {
			return product, nil
		}
	}
	return nil, nil
}

func (p *productRepo) Update(id int, updatedProduct Product) (*Product, error) {
	for i, product := range p.productList {
		if product.ID == id {
			updatedProduct.ID = id
			p.productList[i] = &updatedProduct
			return &updatedProduct, nil
		}
	}
	return nil, nil
}

func (p *productRepo) Delete(id int) (*Product, error) {
	for i, product := range p.productList {
		if product.ID == id {
			p.productList = append(p.productList[:i], p.productList[i+1:]...)
			return product, nil
		}
	}

	return nil, nil
}

func generateInitialProducts(r *productRepo) {

	prd1 := &Product{
		ID:          1,
		Title:       "Orange",
		Description: "Orange is Red. I love Orange",
		Price:       100,
		ImgURL:      "https://media.istockphoto.com/id/185284489/photo/orange.jpg?s=612x612&w=0&k=20&c=m4EXknC74i2aYWCbjxbzZ6EtRaJkdSJNtekh4m1PspE=",
	}

	prd2 := &Product{
		ID:          2,
		Title:       "Apple",
		Description: "Apple is Green. I hate Orange",
		Price:       120,
		ImgURL:      "https://cdn.pixabay.com/photo/2016/09/29/08/33/apple-1702316_1280.jpg",
	}

	prd3 := &Product{
		ID:          3,
		Title:       "Banana",
		Description: "Banana is boring. I don't like Banana at all!",
		Price:       80,
		ImgURL:      "https://cdn.pixabay.com/photo/2016/09/03/20/48/bananas-1642706_1280.jpg",
	}

	prd4 := &Product{
		ID:          4,
		Title:       "Mango",
		Description: "Mango is interesting. I  like Mango very much!",
		Price:       50,
		ImgURL:      "https://img.freepik.com/free-psd/delicious-mango-studio_23-2151843107.jpg?semt=ais_hybrid&w=740&q=80",
	}

	prd5 := &Product{
		ID:          5,
		Title:       "Grapes",
		Description: "Grapes is interesting. It is very helpful for health.",
		Price:       140,
		ImgURL:      "https://media.istockphoto.com/id/184099853/photo/fresh-grapes.jpg?s=612x612&w=0&k=20&c=IxIcZ4M8c4-ksK4bvmtKUp03jaZwRMBcxplyZB-iZ0A=",
	}

	prd6 := &Product{
		ID:          6,
		Title:       "Nut",
		Description: "Nut is nutritious. It is very helpful for health.",
		Price:       70,
		ImgURL:      "https://media.istockphoto.com/id/496689738/photo/assorted-nuts.jpg?s=612x612&w=0&k=20&c=lJhqPaHqwvXiDFNni5nB9EKgvYlqMEljI-0JzaB-ZNA=",
	}

	r.productList = append(r.productList, prd1)
	r.productList = append(r.productList, prd2)
	r.productList = append(r.productList, prd3)
	r.productList = append(r.productList, prd4)
	r.productList = append(r.productList, prd5)
	r.productList = append(r.productList, prd6)
}
