package repository

import (
	"github.com/emms-org/emms-server/internal/model"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// ===== Category =====

func (r *ProductRepository) CreateCategory(cat *model.Category) error {
	return r.db.Create(cat).Error
}

func (r *ProductRepository) UpdateCategory(cat *model.Category) error {
	return r.db.Save(cat).Error
}

func (r *ProductRepository) DeleteCategory(id uint) error {
	return r.db.Delete(&model.Category{}, id).Error
}

func (r *ProductRepository) FindCategoryByID(id uint) (*model.Category, error) {
	var cat model.Category
	err := r.db.First(&cat, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &cat, nil
}

func (r *ProductRepository) ListCategories(parentID *uint) ([]model.Category, error) {
	var cats []model.Category
	query := r.db.Where("status = 1")
	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	}
	err := query.Order("sort ASC").Find(&cats).Error
	return cats, err
}

// ===== Brand =====

func (r *ProductRepository) CreateBrand(brand *model.Brand) error {
	return r.db.Create(brand).Error
}

func (r *ProductRepository) ListBrands() ([]model.Brand, error) {
	var brands []model.Brand
	err := r.db.Where("status = 1").Find(&brands).Error
	return brands, err
}

// ===== SPU =====

func (r *ProductRepository) CreateSPU(spu *model.SPU) error {
	return r.db.Create(spu).Error
}

func (r *ProductRepository) UpdateSPU(spu *model.SPU) error {
	return r.db.Save(spu).Error
}

func (r *ProductRepository) DeleteSPU(id uint) error {
	return r.db.Delete(&model.SPU{}, id).Error
}

func (r *ProductRepository) FindSPUByID(id uint) (*model.SPU, error) {
	var spu model.SPU
	err := r.db.Preload("Category").Preload("Brand").First(&spu, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &spu, nil
}

type SPUListParams struct {
	CategoryID *uint
	Keyword    string
	Status     *int8
	Page       int
	PageSize   int
	Sort       string
}

func (r *ProductRepository) ListSPU(params *SPUListParams) ([]model.SPU, int64, error) {
	var spus []model.SPU
	var total int64

	query := r.db.Model(&model.SPU{}).Preload("Category")

	if params.CategoryID != nil {
		query = query.Where("category_id = ?", *params.CategoryID)
	}
	if params.Keyword != "" {
		query = query.Where("title LIKE ?", "%"+params.Keyword+"%")
	}
	if params.Status != nil {
		query = query.Where("status = ?", *params.Status)
	} else {
		query = query.Where("status = 1")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.PageSize
	sortBy := "created_at DESC"
	if params.Sort == "price_asc" {
		sortBy = "id ASC" // will sort by min price in service layer
	} else if params.Sort == "sales" {
		sortBy = "sales_count DESC"
	}

	err := query.Order(sortBy).Offset(offset).Limit(params.PageSize).Find(&spus).Error
	return spus, total, err
}

// ===== SKU =====

func (r *ProductRepository) CreateSKU(sku *model.SKU) error {
	return r.db.Create(sku).Error
}

func (r *ProductRepository) UpdateSKU(sku *model.SKU) error {
	return r.db.Save(sku).Error
}

func (r *ProductRepository) DeleteSKU(id uint) error {
	return r.db.Delete(&model.SKU{}, id).Error
}

func (r *ProductRepository) FindSKUByID(id uint) (*model.SKU, error) {
	var sku model.SKU
	err := r.db.First(&sku, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &sku, nil
}

func (r *ProductRepository) ListSKUBySPUID(spuID uint) ([]model.SKU, error) {
	var skus []model.SKU
	err := r.db.Where("spu_id = ? AND status = 1", spuID).Find(&skus).Error
	return skus, err
}

func (r *ProductRepository) DeductStock(skuID uint, quantity int) error {
	return r.db.Model(&model.SKU{}).
		Where("id = ? AND stock >= ?", skuID, quantity).
		UpdateColumn("stock", gorm.Expr("stock - ?", quantity)).Error
}

func (r *ProductRepository) IncrStock(skuID uint, quantity int) error {
	return r.db.Model(&model.SKU{}).
		Where("id = ?", skuID).
		UpdateColumn("stock", gorm.Expr("stock + ?", quantity)).Error
}
