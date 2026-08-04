package repository

import (
	"github.com/emms-org/emms-server/internal/model"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// ===== Cart =====

func (r *OrderRepository) CreateCartItem(item *model.CartItem) error {
	return r.db.Create(item).Error
}

func (r *OrderRepository) UpdateCartItem(item *model.CartItem) error {
	return r.db.Save(item).Error
}

func (r *OrderRepository) DeleteCartItem(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.CartItem{}).Error
}

func (r *OrderRepository) FindCartItem(userID, skuID uint) (*model.CartItem, error) {
	var item model.CartItem
	err := r.db.Where("user_id = ? AND sku_id = ?", userID, skuID).First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *OrderRepository) FindCartItemByID(id, userID uint) (*model.CartItem, error) {
	var item model.CartItem
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *OrderRepository) ListCartItems(userID uint) ([]model.CartItem, error) {
	var items []model.CartItem
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *OrderRepository) DeleteSelectedCartItems(userID uint) error {
	return r.db.Where("user_id = ? AND selected = true", userID).Delete(&model.CartItem{}).Error
}

// ===== Order =====

func (r *OrderRepository) CreateOrder(order *model.Order) error {
	return r.db.Create(order).Error
}

func (r *OrderRepository) CreateOrderItems(items []model.OrderItem) error {
	return r.db.Create(&items).Error
}

func (r *OrderRepository) FindOrderByID(id, userID uint) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&order).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) FindOrderByNo(orderNo string) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) UpdateOrder(order *model.Order) error {
	return r.db.Save(order).Error
}

func (r *OrderRepository) ListOrders(userID uint, status *int8, page, pageSize int) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	query := r.db.Model(&model.Order{}).Where("user_id = ?", userID)
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&orders).Error
	return orders, total, err
}

func (r *OrderRepository) ListOrderItems(orderID uint) ([]model.OrderItem, error) {
	var items []model.OrderItem
	err := r.db.Where("order_id = ?", orderID).Find(&items).Error
	return items, err
}

func (r *OrderRepository) UpdateOrderStatus(id uint, status int8) error {
	return r.db.Model(&model.Order{}).Where("id = ?", id).Update("status", status).Error
}
