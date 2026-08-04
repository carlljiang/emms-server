package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/emms-org/emms-server/internal/model"
	"github.com/emms-org/emms-server/internal/repository"
)

var (
	ErrCartItemNotFound = errors.New("cart item not found")
	ErrOrderNotFound    = errors.New("order not found")
	ErrCartEmpty        = errors.New("cart is empty")
	ErrStockInsufficient = errors.New("stock is insufficient")
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// ===== Cart =====

type AddCartReq struct {
	SKUID    uint `json:"sku_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"required,min=1"`
}

func (s *OrderService) AddToCart(userID uint, req *AddCartReq) (*model.CartItem, error) {
	// check SKU exists
	sku, err := s.productRepo.FindSKUByID(req.SKUID)
	if err != nil || sku == nil {
		return nil, errors.New("sku not found")
	}
	if sku.Status != 1 {
		return nil, errors.New("sku is not available")
	}

	// check if already in cart
	existing, _ := s.orderRepo.FindCartItem(userID, req.SKUID)
	if existing != nil {
		existing.Quantity += req.Quantity
		existing.Selected = true
		if err := s.orderRepo.UpdateCartItem(existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	item := &model.CartItem{
		UserID:   userID,
		SKUID:    req.SKUID,
		Quantity: req.Quantity,
		Selected: true,
	}
	if err := s.orderRepo.CreateCartItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

type UpdateCartReq struct {
	Quantity int  `json:"quantity" binding:"required,min=1"`
	Selected *bool `json:"selected"`
}

func (s *OrderService) UpdateCartItem(userID, cartItemID uint, req *UpdateCartReq) error {
	item, err := s.orderRepo.FindCartItemByID(cartItemID, userID)
	if err != nil || item == nil {
		return ErrCartItemNotFound
	}
	item.Quantity = req.Quantity
	if req.Selected != nil {
		item.Selected = *req.Selected
	}
	return s.orderRepo.UpdateCartItem(item)
}

func (s *OrderService) RemoveFromCart(userID, cartItemID uint) error {
	return s.orderRepo.DeleteCartItem(cartItemID, userID)
}

func (s *OrderService) GetCart(userID uint) ([]model.CartItem, error) {
	return s.orderRepo.ListCartItems(userID)
}

// ===== Order =====

type CreateOrderReq struct {
	ReceiverName  string `json:"receiver_name" binding:"required"`
	ReceiverPhone string `json:"receiver_phone" binding:"required"`
	Address       string `json:"address" binding:"required"`
	Remark        string `json:"remark"`
}

type OrderResp struct {
	Order      model.Order      `json:"order"`
	OrderItems []model.OrderItem `json:"order_items"`
}

func (s *OrderService) CreateOrder(userID uint, req *CreateOrderReq) (*OrderResp, error) {
	// get selected cart items
	cartItems, err := s.orderRepo.ListCartItems(userID)
	if err != nil {
		return nil, err
	}

	var selectedItems []model.CartItem
	for _, item := range cartItems {
		if item.Selected {
			selectedItems = append(selectedItems, item)
		}
	}

	if len(selectedItems) == 0 {
		return nil, ErrCartEmpty
	}

	// generate order no
	orderNo := fmt.Sprintf("EM%s%d", time.Now().Format("20060102150405"), userID%10000)

	// create order items
	var totalAmount int64 = 0
	var orderItems []model.OrderItem

	for _, cartItem := range selectedItems {
		sku, err := s.productRepo.FindSKUByID(cartItem.SKUID)
		if err != nil || sku == nil {
			return nil, fmt.Errorf("sku %d not found", cartItem.SKUID)
		}

		// check stock
		if sku.Stock < cartItem.Quantity {
			return nil, fmt.Errorf("%s: stock insufficient (need %d, have %d)", sku.SpecName, cartItem.Quantity, sku.Stock)
		}

		// get SPU info
		spu, _ := s.productRepo.FindSPUByID(sku.SPUID)

		amount := sku.Price * int64(cartItem.Quantity)
		totalAmount += amount

		orderItems = append(orderItems, model.OrderItem{
			SKUID:    sku.ID,
			SPUID:    sku.SPUID,
			SPUTitle: func() string { if spu != nil {return spu.Title}; return "" }(),
			SKUSpec:  sku.SpecName,
			Image:    sku.Image,
			Price:    sku.Price,
			Quantity: cartItem.Quantity,
			Amount:   amount,
		})
	}

	// create order
	order := &model.Order{
		OrderNo:       orderNo,
		UserID:        userID,
		TotalAmount:   totalAmount,
		PayAmount:     totalAmount,
		Status:        0, // pending
		ReceiverName:  req.ReceiverName,
		ReceiverPhone: req.ReceiverPhone,
		Address:       req.Address,
		Remark:        req.Remark,
	}

	if err := s.orderRepo.CreateOrder(order); err != nil {
		return nil, err
	}

	// assign order ID to order items
	for i := range orderItems {
		orderItems[i].OrderID = order.ID
	}

	if err := s.orderRepo.CreateOrderItems(orderItems); err != nil {
		return nil, err
	}

	// deduct stock
	for _, oi := range orderItems {
		if err := s.productRepo.DeductStock(oi.SKUID, oi.Quantity); err != nil {
			return nil, fmt.Errorf("failed to deduct stock for sku %d: %w", oi.SKUID, err)
		}
	}

	// clear cart for selected items
	_ = s.orderRepo.DeleteSelectedCartItems(userID)

	return &OrderResp{
		Order:      *order,
		OrderItems: orderItems,
	}, nil
}

func (s *OrderService) GetOrder(userID, orderID uint) (*OrderResp, error) {
	order, err := s.orderRepo.FindOrderByID(orderID, userID)
	if err != nil || order == nil {
		return nil, ErrOrderNotFound
	}

	items, err := s.orderRepo.ListOrderItems(orderID)
	if err != nil {
		return nil, err
	}

	return &OrderResp{
		Order:      *order,
		OrderItems: items,
	}, nil
}

func (s *OrderService) ListOrders(userID uint, status *int8, page, pageSize int) ([]model.Order, int64, error) {
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	return s.orderRepo.ListOrders(userID, status, page, pageSize)
}

func (s *OrderService) CancelOrder(userID, orderID uint) error {
	order, err := s.orderRepo.FindOrderByID(orderID, userID)
	if err != nil || order == nil {
		return ErrOrderNotFound
	}

	if order.Status != 0 {
		return errors.New("only pending orders can be cancelled")
	}

	// restore stock
	items, _ := s.orderRepo.ListOrderItems(orderID)
	for _, item := range items {
		_ = s.productRepo.IncrStock(item.SKUID, item.Quantity)
	}

	now := time.Now()
	order.Status = 4 // cancelled
	order.CancelledAt = &now
	return s.orderRepo.UpdateOrder(order)
}
