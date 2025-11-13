package repositories

import (
	"go-crud-learning/product/models"
	"gorm.io/gorm"
)


type ProductRepositoryInterface interface{
	GetAll() ([]models.Product,error)
	GetByID(id int)(*models.Product,error)
	Create(product *models.Product)
	Update(product *models.Product) error
	Delete(id int) error
}

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository{
	return &ProductRepository{db: db}
}

func (repo *ProductRepository) GetAll() ([]models.Product,error){
	var products []models.Product
	result := repo.db.Find(&products)
	return products,result.Error
}

func (repo *ProductRepository) GetByID(id int) (*models.Product,error){
	var product models.Product
	result := repo.db.First(&product,id)
	return &product,result.Error
}

func (repo *ProductRepository)Create(product *models.Product)(*models.Product,error){
	result := repo.db.Create(product)
	return product,result.Error
}

func (repo *ProductRepository) Update(id int,updated *models.Product)(*models.Product,error){
	var product models.Product
	if err:= repo.db.First(&product,id).Error; err!=nil{
		return nil,err
	}
	repo.db.Model(&product).Updates(updated)
	return &product, nil
}

func (r *ProductRepository) Delete(id int) error {
	return r.db.Delete(&models.Product{}, id).Error
}