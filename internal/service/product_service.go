package service

import (
	"errors"

	"github.com/emms-org/emms-server/internal/model"
	"github.com/emms-org/emms-server/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// ===== Category =====

type CreateCategoryReq struct {
	ParentID *uint  `json:"parent_id"`
	Name     string `json:"name" binding:"required,max=64"`
	Sort     int    `json:"sort"`
	Icon     string `json:"icon"`
}

func (s *ProductService) CreateCategory(req *CreateCategoryReq) (*model.Category, error) {
	cat := &model.Category{
		ParentID: req.ParentID,
		Name:     req.Name,
		Sort:     req.Sort,
		Icon:     req.Icon,
		Status:   1,
	}
	if err := s.repo.CreateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *ProductService) UpdateCategory(id uint, req *CreateCategoryReq) (*model.Category, error) {
	cat, err := s.repo.FindCategoryByID(id)
	if err != nil || cat == nil {
		return nil, errors.New("category not found")
	}
	cat.ParentID = req.ParentID
	cat.Name = req.Name
	cat.Sort = req.Sort
	cat.Icon = req.Icon
	if err := s.repo.UpdateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *ProductService) DeleteCategory(id uint) error {
	return s.repo.DeleteCategory(id)
}

func (s *ProductService) ListCategories(parentID *uint) ([]model.Category, error) {
	return s.repo.ListCategories(parentID)
}

// ===== Brand =====

type CreateBrandReq struct {
	Name string `json:"name" binding:"required"`
	Logo string `json:"logo"`
}

func (s *ProductService) CreateBrand(req *CreateBrandReq) (*model.Brand, error) {
	brand := &model.Brand{
		Name:   req.Name,
		Logo:   req.Logo,
		Status: 1,
	}
	if err := s.repo.CreateBrand(brand); err != nil {
		return nil, err
	}
	return brand, nil
}

func (s *ProductService) ListBrands() ([]model.Brand, error) {
	return s.repo.ListBrands()
}

// ===== SPU =====

type CreateSPUReq struct {
	CategoryID  uint   `json:"category_id" binding:"required"`
	BrandID     *uint  `json:"brand_id"`
	Title       string `json:"title" binding:"required,max=255"`
	SubTitle    string `json:"sub_title"`
	Description string `json:"description"`
	MainImage   string `json:"main_image"`
	Images      string `json:"images"`
}

func (s *ProductService) CreateSPU(req *CreateSPUReq) (*model.SPU, error) {
	spu := &model.SPU{
		CategoryID:  req.CategoryID,
		BrandID:     req.BrandID,
		Title:       req.Title,
		SubTitle:    req.SubTitle,
		Description: req.Description,
		MainImage:   req.MainImage,
		Images:      req.Images,
		Status:      0, // draft
	}
	if err := s.repo.CreateSPU(spu); err != nil {
		return nil, err
	}
	return spu, nil
}

func (s *ProductService) UpdateSPU(id uint, req *CreateSPUReq) (*model.SPU, error) {
	spu, err := s.repo.FindSPUByID(id)
	if err != nil || spu == nil {
		return nil, errors.New("spu not found")
	}
	spu.CategoryID = req.CategoryID
	spu.BrandID = req.BrandID
	spu.Title = req.Title
	spu.SubTitle = req.SubTitle
	spu.Description = req.Description
	spu.MainImage = req.MainImage
	spu.Images = req.Images
	if err := s.repo.UpdateSPU(spu); err != nil {
		return nil, err
	}
	return spu, nil
}

func (s *ProductService) DeleteSPU(id uint) error {
	return s.repo.DeleteSPU(id)
}

func (s *ProductService) UpdateSPUStatus(id uint, status int8) error {
	spu, err := s.repo.FindSPUByID(id)
	if err != nil || spu == nil {
		return errors.New("spu not found")
	}
	spu.Status = status
	return s.repo.UpdateSPU(spu)
}

func (s *ProductService) GetSPUDetail(id uint) (*model.SPU, []model.SKU, int64, error) {
	spu, err := s.repo.FindSPUByID(id)
	if err != nil || spu == nil {
		return nil, nil, 0, errors.New("spu not found")
	}

	skus, err := s.repo.ListSKUBySPUID(spu.ID)
	if err != nil {
		return nil, nil, 0, err
	}

	var minPrice int64 = 0
	if len(skus) > 0 {
		minPrice = skus[0].Price
		for _, sk := range skus {
			if sk.Price < minPrice {
				minPrice = sk.Price
			}
		}
	}

	return spu, skus, minPrice, nil
}

type SPUListParams struct {
	CategoryID *uint  `form:"category_id"`
	Keyword    string `form:"keyword"`
	Status     *int8  `form:"status"`
	Page       int    `form:"page" binding:"omitempty,min=1"`
	PageSize   int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	Sort       string `form:"sort"`
}

func (s *ProductService) ListSPU(params *SPUListParams) ([]model.SPU, int64, error) {
	if params.Page == 0 {
		params.Page = 1
	}
	if params.PageSize == 0 {
		params.PageSize = 20
	}

	repoParams := &repository.SPUListParams{
		CategoryID: params.CategoryID,
		Keyword:    params.Keyword,
		Status:     params.Status,
		Page:       params.Page,
		PageSize:   params.PageSize,
		Sort:       params.Sort,
	}

	return s.repo.ListSPU(repoParams)
}

// ===== SKU =====

type CreateSKUReq struct {
	SPUID    uint   `json:"spu_id" binding:"required"`
	SpecName string `json:"spec_name" binding:"required"`
	SpecCode string `json:"spec_code"`
	Price    int64  `json:"price" binding:"required,min=1"`
	Stock    int    `json:"stock" binding:"min=0"`
	Image    string `json:"image"`
}

func (s *ProductService) CreateSKU(req *CreateSKUReq) (*model.SKU, error) {
	sku := &model.SKU{
		SPUID:    req.SPUID,
		SpecName: req.SpecName,
		SpecCode: req.SpecCode,
		Price:    req.Price,
		Stock:    req.Stock,
		Image:    req.Image,
		Status:   1,
	}
	if err := s.repo.CreateSKU(sku); err != nil {
		return nil, err
	}
	return sku, nil
}

func (s *ProductService) UpdateSKU(id uint, req *CreateSKUReq) (*model.SKU, error) {
	sku, err := s.repo.FindSKUByID(id)
	if err != nil || sku == nil {
		return nil, errors.New("sku not found")
	}
	sku.SpecName = req.SpecName
	sku.SpecCode = req.SpecCode
	sku.Price = req.Price
	sku.Stock = req.Stock
	sku.Image = req.Image
	if err := s.repo.UpdateSKU(sku); err != nil {
		return nil, err
	}
	return sku, nil
}

func (s *ProductService) DeleteSKU(id uint) error {
	return s.repo.DeleteSKU(id)
}

func (s *ProductService) ListSKU(spuID uint) ([]model.SKU, error) {
	return s.repo.ListSKUBySPUID(spuID)
}
