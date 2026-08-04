package model

import (
	"time"

	"gorm.io/gorm"
)

// Order — 订单主表
type Order struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	OrderNo     string         `gorm:"uniqueIndex;size:32;not null" json:"order_no"`
	UserID      uint           `gorm:"index;not null" json:"user_id"`
	TotalAmount int64          `gorm:"not null" json:"total_amount"`      // 单位:分
	PayAmount   int64          `gorm:"not null" json:"pay_amount"`        // 实付金额 (分)
	Status      int8           `gorm:"default:0;index" json:"status"`     // 0:pending 1:paid 2:shipped 3:completed 4:cancelled
	ReceiverName string        `gorm:"size:64" json:"receiver_name"`
	ReceiverPhone string       `gorm:"size:20" json:"receiver_phone"`
	Address      string        `gorm:"size:512" json:"address"`
	Remark       string        `gorm:"size:512" json:"remark"`
	PaidAt       *time.Time    `json:"paid_at,omitempty"`
	ShippedAt    *time.Time    `json:"shipped_at,omitempty"`
	CompletedAt  *time.Time    `json:"completed_at,omitempty"`
	CancelledAt  *time.Time    `json:"cancelled_at,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Order) TableName() string {
	return "orders"
}

// OrderItem — 订单明细
type OrderItem struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	OrderID   uint           `gorm:"index;not null" json:"order_id"`
	SPUID     uint           `gorm:"not null" json:"spu_id"`
	SKUID     uint           `gorm:"not null" json:"sku_id"`
	SPUTitle  string         `gorm:"size:255;not null" json:"spu_title"`
	SKUSpec   string         `gorm:"size:255;not null" json:"sku_spec"`
	Image     string         `gorm:"size:512" json:"image"`
	Price     int64          `gorm:"not null" json:"price"`    // 单价(分)
	Quantity  int            `gorm:"not null" json:"quantity"`
	Amount    int64          `gorm:"not null" json:"amount"`   // 小计(分)
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (OrderItem) TableName() string {
	return "order_item"
}

// CartItem — 购物车
type CartItem struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"index:idx_user_sku,unique;not null" json:"user_id"`
	SKUID     uint           `gorm:"index:idx_user_sku,unique;not null" json:"sku_id"`
	Quantity  int            `gorm:"not null;default:1" json:"quantity"`
	Selected  bool           `gorm:"default:true" json:"selected"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (CartItem) TableName() string {
	return "cart_item"
}
