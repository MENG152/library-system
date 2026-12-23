package repository

import (
	"library_system/model"

	"gorm.io/gorm"
)

type RecordRepository interface {
	Create(record *model.BorrowRecord) error
	Update(record *model.BorrowRecord) error
	ListByUser(userID uint) ([]model.BorrowRecord, error)
	FindActiveByUserAndBook(userID, bookID uint) (*model.BorrowRecord, error)
	Delete(recordID uint) error
}

type recordRepository struct {
	db *gorm.DB
}

func NewBorrowRepository(db *gorm.DB) RecordRepository {
	return &recordRepository{db: db}
}

func (r *recordRepository) Create(record *model.BorrowRecord) error {
	return r.db.Create(record).Error
}

func (r *recordRepository) Update(record *model.BorrowRecord) error {
	return r.db.Save(record).Error
}

func (r *recordRepository) ListByUser(userID uint) ([]model.BorrowRecord, error) {
	var records []model.BorrowRecord
	// 图书可能已被软删除，历史记录仍需要带出书名
	err := r.db.
		Preload("Book", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Where("user_id = ?", userID).
		Order("id DESC").
		Find(&records).Error
	return records, err
}

func (r *recordRepository) Delete(recordID uint) error {
	var record model.BorrowRecord
	err := r.db.Where("id = ?", recordID).First(&record).Error
	if err != nil {
		return err
	}
	err = r.db.Delete(&model.BorrowRecord{}, recordID).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *recordRepository) FindActiveByUserAndBook(userID, bookID uint) (*model.BorrowRecord, error) {
	var record model.BorrowRecord
	err := r.db.Where("user_id = ? AND book_id = ? AND status = ?",
		userID, bookID, model.StatusBorrowed).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}
