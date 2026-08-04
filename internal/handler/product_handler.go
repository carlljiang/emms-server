package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/emms-org/emms-server/internal/service"
	"github.com/emms-org/emms-server/pkg/response"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// ===== Category =====

// CreateCategory POST /api/product/category
func (h *ProductHandler) CreateCategory(c *gin.Context) {
	var req service.CreateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cat, err := h.svc.CreateCategory(&req)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Created(c, cat)
}

// UpdateCategory PUT /api/product/category/:id
func (h *ProductHandler) UpdateCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req service.CreateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cat, err := h.svc.UpdateCategory(uint(id), &req)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, cat)
}

// DeleteCategory DELETE /api/product/category/:id
func (h *ProductHandler) DeleteCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.svc.DeleteCategory(uint(id)); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, "deleted", nil)
}

// ListCategories GET /api/product/categories
func (h *ProductHandler) ListCategories(c *gin.Context) {
	var parentID *uint
	if pid := c.Query("parent_id"); pid != "" {
		id, _ := strconv.ParseUint(pid, 10, 32)
		u := uint(id)
		parentID = &u
	}
	cats, err := h.svc.ListCategories(parentID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, cats)
}

// ===== Brand =====

// CreateBrand POST /api/product/brand
func (h *ProductHandler) CreateBrand(c *gin.Context) {
	var req service.CreateBrandReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	brand, err := h.svc.CreateBrand(&req)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Created(c, brand)
}

// ListBrands GET /api/product/brands
func (h *ProductHandler) ListBrands(c *gin.Context) {
	brands, err := h.svc.ListBrands()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, brands)
}

// ===== SPU =====

// CreateSPU POST /api/product/spu
func (h *ProductHandler) CreateSPU(c *gin.Context) {
	var req service.CreateSPUReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	spu, err := h.svc.CreateSPU(&req)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Created(c, spu)
}

// UpdateSPU PUT /api/product/spu/:id
func (h *ProductHandler) UpdateSPU(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req service.CreateSPUReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	spu, err := h.svc.UpdateSPU(uint(id), &req)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, spu)
}

// DeleteSPU DELETE /api/product/spu/:id
func (h *ProductHandler) DeleteSPU(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.svc.DeleteSPU(uint(id)); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, "deleted", nil)
}

// UpdateSPUStatus PUT /api/product/spu/:id/status
func (h *ProductHandler) UpdateSPUStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		Status int8 `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.UpdateSPUStatus(uint(id), req.Status); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, "status updated", nil)
}

// GetSPU GET /api/product/spu/:id
func (h *ProductHandler) GetSPU(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	spu, skus, minPrice, err := h.svc.GetSPUDetail(uint(id))
	if err != nil {
		response.NotFound(c, "spu not found")
		return
	}
	response.Success(c, gin.H{
		"spu":       spu,
		"skus":      skus,
		"min_price": minPrice,
	})
}

// ListSPU GET /api/product/spu
func (h *ProductHandler) ListSPU(c *gin.Context) {
	var params service.SPUListParams
	if err := c.ShouldBindQuery(&params); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	spus, total, err := h.svc.ListSPU(&params)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	if params.Page == 0 {
		params.Page = 1
	}
	if params.PageSize == 0 {
		params.PageSize = 20
	}
	response.Page(c, spus, total, params.Page, params.PageSize)
}

// ===== SKU =====

// CreateSKU POST /api/product/sku
func (h *ProductHandler) CreateSKU(c *gin.Context) {
	var req service.CreateSKUReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	sku, err := h.svc.CreateSKU(&req)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Created(c, sku)
}

// UpdateSKU PUT /api/product/sku/:id
func (h *ProductHandler) UpdateSKU(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req service.CreateSKUReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	sku, err := h.svc.UpdateSKU(uint(id), &req)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, sku)
}

// DeleteSKU DELETE /api/product/sku/:id
func (h *ProductHandler) DeleteSKU(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.svc.DeleteSKU(uint(id)); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, "deleted", nil)
}
