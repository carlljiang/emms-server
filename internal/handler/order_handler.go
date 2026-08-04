package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/emms-org/emms-server/internal/service"
	"github.com/emms-org/emms-server/pkg/response"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// ===== Cart =====

// AddToCart POST /api/cart
func (h *OrderHandler) AddToCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req service.AddCartReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.svc.AddToCart(userID, &req)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Created(c, item)
}

// UpdateCart PUT /api/cart/:id
func (h *OrderHandler) UpdateCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req service.UpdateCartReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.UpdateCartItem(userID, uint(id), &req); err != nil {
		if err == service.ErrCartItemNotFound {
			response.NotFound(c, "cart item not found")
			return
		}
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// RemoveFromCart DELETE /api/cart/:id
func (h *OrderHandler) RemoveFromCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.svc.RemoveFromCart(userID, uint(id)); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, "removed", nil)
}

// GetCart GET /api/cart
func (h *OrderHandler) GetCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	items, err := h.svc.GetCart(userID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, items)
}

// ===== Order =====

// CreateOrder POST /api/order
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req service.CreateOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	resp, err := h.svc.CreateOrder(userID, &req)
	if err != nil {
		switch err {
		case service.ErrCartEmpty:
			response.BadRequest(c, "cart is empty, please add items first")
		default:
			response.ServerError(c, err.Error())
		}
		return
	}
	response.Created(c, resp)
}

// GetOrder GET /api/order/:id
func (h *OrderHandler) GetOrder(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	resp, err := h.svc.GetOrder(userID, uint(id))
	if err != nil {
		if err == service.ErrOrderNotFound {
			response.NotFound(c, "order not found")
			return
		}
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, resp)
}

// ListOrders GET /api/order
func (h *OrderHandler) ListOrders(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var status *int8
	if s := c.Query("status"); s != "" {
		v, _ := strconv.ParseInt(s, 10, 8)
		st := int8(v)
		status = &st
	}

	orders, total, err := h.svc.ListOrders(userID, status, page, pageSize)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Page(c, orders, total, page, pageSize)
}

// CancelOrder PUT /api/order/:id/cancel
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.svc.CancelOrder(userID, uint(id)); err != nil {
		if err == service.ErrOrderNotFound {
			response.NotFound(c, "order not found")
			return
		}
		response.BadRequest(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, "order cancelled", nil)
}
