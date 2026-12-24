package model

import (
	"time"

	"gorm.io/gorm"
)

// const 用来定义常量--编译期就确定，运行过程中不能被修改的值
const (
	RoleAdmin = "admin"
	RoleUser  = "user"

	StatusBorrowed = "borrowed"
	StatusReturned = "returned"
)

// User 系统用户：管理员与普通用户。
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:50;uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Role         string    `gorm:"size:20;not null;default:user" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Book 图书信息。使用软删除，保证借阅记录可追溯。
type Book struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	Title      string         `gorm:"size:200;not null;index" json:"title"` //不能设为唯一索引，软删除后唯一索引依然会起作用
	Author     string         `gorm:"size:100;not null" json:"author"`
	Published  string         `gorm:"size:200;not null" json:"published"`
	Categorise string         `gorm:"size:200;not null" json:"categorise"`
	Stock      int            `gorm:"not null;default:0" json:"stock"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"` //DeletedAt 建议加索引
}

// BorrowRecord 借阅记录。
type BorrowRecord struct {
	ID       uint       `gorm:"primaryKey" json:"id"`
	UserID   uint       `gorm:"not null;index" json:"user_id"`
	BookID   uint       `gorm:"not null;index" json:"book_id"`
	Status   string     `gorm:"size:20;not null;default:borrowed" json:"status"`
	BorrowAt time.Time  `json:"borrow_at"`
	ReturnAt *time.Time `json:"return_at,omitempty"`                     //归还时间可以为nil
	User     User       `gorm:"foreignKey:UserID" json:"user,omitempty"` //告诉gorm通过UserID关联到User模型的主键
	Book     Book       `gorm:"foreignKey:BookID" json:"book,omitempty"` //可选字段可加omitempty
}

//通过外键查数据
/*
var records []model.BorrowRecord
err := db.Preload("User").Preload("Book").  不加这一行，User 和 Book 会是空结构体
    Where("user_id = ?", userID).
    Find(&records).Error
*/
