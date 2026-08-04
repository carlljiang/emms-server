package model

import (
	"time"

	"gorm.io/gorm"
)

// Category — 商品类目
type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	ParentID  *uint          `gorm:"index;default:0" json:"parent_id"`
	Name      string         `gorm:"size:64;not null" json:"name"`
	Sort      int            `gorm:"default:0" json:"sort"`
	Icon      string         `gorm:"size:512" json:"icon"`
	Status    int8           `gorm:"default:1" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Category) TableName() string {
	return "category"
}

// Brand — 品牌
type Brand struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:128;not null" json:"name"`
	Logo      string         `gorm:"size:512" json:"logo"`
	Status    int8           `gorm:"default:1" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Brand) TableName() string {
	return "brand"
}

// SPU — Standard Product Unit
type SPU struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CategoryID  uint           `gorm:"index;not null" json:"category_id"`
	BrandID     *uint          `gorm:"index" json:"brand_id"`
	Title       string         `gorm:"size:255;not null" json:"title"`
	SubTitle    string         `gorm:"size:255" json:"sub_title"`
	Description string         `gorm:"type:text" json:"description"`
	MainImage   string         `gorm:"size:512" json:"main_image"`
	Images      string         `gorm:"type:text" json:"images"` // JSON array of image URLs
	Status      int8           `gorm:"default:1;index" json:"status"` // 0:draft 1:on_sale 2:off_sale
	SalesCount  int64          `gorm:"default:0" json:"sales_count"`
	ViewCount   int64          `gorm:"default:0" json:"view_count"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Brand    *Brand    `gorm:"foreignKey:BrandID" json:"brand,omitempty"`
}

func (SPU) TableName() string {
	return "spu"
}

// SKU — Stock Keeping Unit
type SKU struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	SPUID     uint           `gorm:"index;not null" json:"spu_id"`
	SpecName  string         `gorm:"size:255;not null" json:"spec_name"`  // e.g. "颜色:红,尺码:XL"
	SpecCode  string         `gorm:"size:128" json:"spec_code"`           // unique SKU code
	Price     int64          `gorm:"not null" json:"price"`               // 单位:分
	Stock     int            `gorm:"not null;default:0" json:"stock"`
	Image     string         `gorm:"size:512" json:"image"`               // SKU 图片
	Status    int8           `gorm:"default:1" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (SKU) TableName() string {
	return "sku"
}
