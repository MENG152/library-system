package repository

import (
	//包名一般都是小写
	"library_system/model"

	"gorm.io/gorm"
)

type BookRepository interface {
	Create(book *model.Book) error
	Update(book *model.Book) error
	Delete(id uint) error
	FindByID(id uint) (*model.Book, error)
	List(keyword string, category string) ([]model.Book, error)
}

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) BookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) Create(book *model.Book) error {
	return r.db.Create(book).Error
}

func (r *bookRepository) Update(book *model.Book) error {
	return r.db.Save(book).Error //可能会覆盖原数据
}

func (r *bookRepository) Delete(id uint) error {
	return r.db.Delete(&model.Book{}, id).Error
}

func (r *bookRepository) FindByID(id uint) (*model.Book, error) {
	var book model.Book
	if err := r.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *bookRepository) List(keyword string, category string) ([]model.Book, error) {
	var books []model.Book
	query := r.db.Order("id DESC")
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR author LIKE ?", like, like)
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}
	if err := query.Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}
