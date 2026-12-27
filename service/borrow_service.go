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
	ErrAlreadyReturned     = errors.New("该书已归还")
	ErrBorrowRecordMissing = errors.New("未找到可归还的借阅记录")
)

type BorrowService interface {
	Borrow(userID, bookID uint) error
	Return(userID, bookID uint) error
	ListMyRecords(userID uint) ([]model.BorrowRecord, error)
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
		//原子操作
		res := tx.Model(&model.Book{}).
			Where("id = ? AND stock > 0", bookID).
			Update("stock", gorm.Expr("stock-1")) //UPDATE只告诉成功改了几行，不会返回有没有找到书
		//行锁：数据库在修改某一条记录时，把这一行锁住，直到当前事务提交或回滚才释放
		if res.Error != nil {
			return res.Error
		}

		if res.RowsAffected == 0 {
			var count int64
			if err := res.Model(&model.Book{}).Where("id = ?", bookID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return ErrBookNotFound
			}
			return ErrBookUnavailable
		}

		//抢到锁后才判断是否重复借阅
		var recordCount int64
		if err := tx.Model(&model.BorrowRecord{}).
			Where("user_id = ? AND book_id = ? AND status = ?", userID, bookID, model.StatusBorrowed).
			Count(&recordCount).Error; err != nil {
			return err
		}
		if recordCount != 0 {
			return ErrAlreadyBorrowed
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
		now := time.Now()

		//先查看有没有借书记录并修改
		res := tx.Model(&model.BorrowRecord{}).
			Where("user_id = ? AND book_id = ? AND status = ?", userID, bookID, model.StatusBorrowed).
			Updates(map[string]any{
				"status":    model.StatusReturned,
				"return_at": &now,
			})
		if res.Error != nil {
			return res.Error
		}
		//判断是否修改了数据
		if res.RowsAffected == 0 {
			var count int64
			if err := tx.Model(&model.BorrowRecord{}).
				Where("user_id = ? AND book_id = ? AND status = ?", userID, bookID, model.StatusReturned).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return ErrAlreadyReturned
			}
			return ErrBorrowRecordMissing
		}

		//修改图书库存。图书被删除时，只修改记录，不修改库存
		res = tx.Model(&model.Book{}).Where("id = ?", bookID).Update("stock", gorm.Expr("stock + 1"))
		return res.Error
	})
}

func (s *borrowService) ListMyRecords(userID uint) ([]model.BorrowRecord, error) {
	return s.borrowRepo.ListByUser(userID)
}
