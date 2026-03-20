package models

import (
	"time"
)

// BaseAudit contains the common fields for all tables
type BaseAudit struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedBy string    `json:"updated_by"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// BrokerMaster represents ts_broker_master table
type BrokerMaster struct {
	BaseAudit
	BrokerName string `json:"broker_name" gorm:"size:255;not null"`
	BrokerCode string `json:"broker_code" gorm:"size:50;unique;not null"`
	DomainName string `json:"domain" gorm:"size:255;unique"`
	Status     string `json:"status" gorm:"size:20;default:'active'"` // active/inactive
}

func (BrokerMaster) TableName() string {
	return "ts_brokers_master"
}

// Role represents ts_roles table
type Role struct {
	BaseAudit
	RoleName string `json:"role_name" gorm:"size:50;not null"` // super_admin / admin / staff
	BrokerID int    `json:"broker_id" gorm:"not null"`
}

func (Role) TableName() string {
	return "ts_roles"
}

// User represents ts_users table
type User struct {
	BaseAudit
	Username string `json:"username" gorm:"size:100;unique;not null"`
	Password string `json:"password" gorm:"size:255;not null"`
	RoleID   int    `json:"role_id" gorm:"not null"`
	BrokerID int    `json:"broker_id" gorm:"not null"`
	Fullname string `json:"fullname" gorm:"size:255;not null"`
	Status   string `json:"status" gorm:"size:20;default:'Y'"`
}

func (User) TableName() string {
	return "ts_users"
}

// RoleMenu represents ts_role_menu table
type RoleMenu struct {
	BaseAudit
	RoleID       int    `json:"role_id" gorm:"not null"`
	MenuName     string `json:"menu_name" gorm:"size:100;not null"`
	MenuPath     string `json:"menu_path" gorm:"size:255;not null"`
	Icon         string `json:"icon" gorm:"size:50"`
	DisplayOrder int    `json:"display_order" gorm:"default:0"`
}

func (RoleMenu) TableName() string {
	return "ts_role_menu"
}

// Product represents ts_products table
type Product struct {
	BaseAudit
	ProductName string  `json:"product_name" gorm:"size:255;not null"`
	Price       float64 `json:"price" gorm:"type:decimal(10,2);not null"`
	Stock       int     `json:"stock" gorm:"not null;default:0"`
	Discount    float64 `json:"discount" gorm:"type:decimal(5,2);default:0"`
	BrokerID    int     `json:"broker_id" gorm:"not null"`
}

func (Product) TableName() string {
	return "ts_products"
}

// Order represents ts_orders table
type Order struct {
	BaseAudit
	BrokerID       int     `json:"broker_id" gorm:"not null"`
	Order_Date     string  `json:"order_date" default:"CURRENT_DATE"` // Following user requested schema
	DiscountAmount float64 `json:"discount_amount" gorm:"type:decimal(10,2)"`
	TotalAmount    float64 `json:"total_amount" gorm:"type:decimal(10,2);not null"`
}

func (Order) TableName() string {
	return "ts_orders"
}

// OrderItem represents ts_order_items table
type OrderItem struct {
	BaseAudit
	OrderID   int     `json:"order_id" gorm:"not null"`
	ProductID int     `json:"product_id" gorm:"not null"`
	Quantity  int     `json:"quantity" gorm:"not null"`
	Price     float64 `json:"price" gorm:"type:decimal(10,2);not null"`
	Discount  float64 `json:"discount" gorm:"type:decimal(5,2);default:0"`
}

func (OrderItem) TableName() string {
	return "ts_order_items"
}

// DTOs for Auth
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type MenuItem struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type LoginResponse struct {
	User          User          `json:"user"`
	Role          string        `json:"role"`
	BrokerID      int           `json:"broker_id"`
	Menus         []MenuItem    `json:"menus"`
	BrokerDetails BrokerDetails `json:"brokerDetails"`
}

// ApiResponse is used as a generic HTTP response wrapper across all controllers
type ApiResponse struct {
	Status string      `json:"status"`
	ErrMsg string      `json:"errMsg,omitempty"`
	Data   interface{} `json:"data,omitempty"`
}

type BrokerDetails struct {
	BrokerID   int    `json:"broker_id" gorm:"not null"`
	BrokerName string `json:"broker_name" gorm:"size:255;not null"`
	Logo       string `json:"logo" gorm:"size:255"`
}
