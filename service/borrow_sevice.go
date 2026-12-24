package service

import (
	"errors"
	"library_system/model"
	"library_system/repository"
	"time"

	"gorm.io/gorm"
)

var (
	ErrBookUnavailable     = errors.New("图书库存不足")
	ErrAlreadyBorrowed     = errors.New("你已借阅该书且尚未归还")
	ErrBorrowRecordMissing = errors.New("未找到可归还的借阅记录")
)

type BorrowService interface {
	Borrow(userID, bookID uint) error
	Return(userID, bookID uint) error
	ListMyRecords(userID uint) ([]model.BorrowRecord, error)
	Delete(recordID uint) error
}

type borrowService struct {
	borrowRepo repository.RecordRepository
	bookRepo   repository.BookRepository
	db         *gorm.DB
}

func NewBorrowService(borrowRepo repository.RecordRepository, bookRepo repository.BookRepository, db *gorm.DB) BorrowService {
	return &borrowService{borrowRepo: borrowRepo, bookRepo: bookRepo, db: db}
}

func (s *borrowService) Borrow(userID, bookID uint) error {
	//使用 GORM 闭包事务：保证「修改借阅记录」和「修改图书库存」这两个数据库操作，同时成功或者同时失败，不会出现数据不一致,回调函数能自动管理事务，不用手动管理
	return s.db.Transaction(func(tx *gorm.DB) error {
		var book model.Book
		//查找书是否存在
		err := tx.Where("id = ?", bookID).First(&book).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrBookNotFound
			}
			return err
		}

		//判断库存
		if book.Stock < 1 {
			return ErrBookUnavailable
		}
		//修改图书库存
		book.Stock--

		//修改库存
		if err = tx.Model(&book).Update("stock", book.Stock).Error; err != nil {
			return err
		}

		//添加记录
		record := &model.BorrowRecord{
			UserID:   userID,
			BookID:   bookID,
			Status:   model.StatusBorrowed,
			BorrowAt: time.Now(),
		}
		return tx.Create(record).Error
	})
}

func (s *borrowService) Return(userID, bookID uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var record model.BorrowRecord
		err := tx.Where("user_id=? AND book_id=? AND status=?", userID, bookID, model.StatusBorrowed).First(&record).Error //gorm自动将驼峰命名改为蛇形命名
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrBorrowRecordMissing
			}
			return err
		}

		//修改记录
		now := time.Now()
		record.Status = model.StatusReturned
		record.ReturnAt = &now
		if err := tx.Save(record).Error; err != nil { //最好传指针
			return err
		}

		//修改图书信息
		var book model.Book
		//查找图书信息
		err = tx.First(&book, bookID).Error
		if err != nil {
			// 图书已被删除时只更新借阅记录，不再回补库存。
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}

		//修改库存
		book.Stock++
		return tx.Save(&book).Error
	})
}

func (s *borrowService) ListMyRecords(userID uint) ([]model.BorrowRecord, error) {
	return s.borrowRepo.ListByUser(userID)
}

func (s *borrowService) Delete(recordID uint) error {
	return s.borrowRepo.Delete(recordID)
}
