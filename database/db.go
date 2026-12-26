package database

import (
	"errors"
	"library_system/model"
	"os"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrDatabaseFailure = errors.New("数据库连接失败")
	ErrAdminFailure    = errors.New("初始化管理员失败")
)

// 创建数据库
func Init(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		return nil, ErrDatabaseFailure
	}

	// 自动迁移，创建/更新表结构（不会删除列）
	if err := db.AutoMigrate(&model.User{}, &model.Book{}, &model.BorrowRecord{}); err != nil {
		return nil, ErrDatabaseFailure
	}

	if err := seedAdmin(db); err != nil {
		return nil, ErrAdminFailure
	}

	return db, nil
}

// 初始化默认管理员
func seedAdmin(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.User{}).Where("role = ?", model.RoleAdmin).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	secret := os.Getenv("ADMIN_SECRET")
	hash, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := model.User{
		Username:     "admin",
		PasswordHash: string(hash),
		Role:         model.RoleAdmin,
	}
	return db.Create(&admin).Error
}
