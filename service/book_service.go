package service

import (
	"errors"
	"library_system/model"
	"library_system/repository"

	"gorm.io/gorm"
)

var (
	ErrBookNotFound   = errors.New("图书不存在")
	ErrbookExists     = errors.New("图书已存在")
	ErrInvalidStock   = errors.New("库存不能为负数")
	ErrInvalidBook    = errors.New("书名和作者不能为空")
	ErrInvalidKeyword = errors.New("关键字不能为空")
)

type BookInput struct {
	Title      string `json:"title"`
	Author     string `json:"author"`
	Stock      int    `json:"stock"`
	Published  string `json:"published"`
	Categorise string `json:"categorise"`
}

type BookService interface {
	List(keyword string) ([]model.Book, error)
	Create(input BookInput) (*model.Book, error)
	Update(id uint, input BookInput) (*model.Book, error)
	Delete(id uint) error
}

type bookService struct {
	bookRepo repository.BookRepository
}

func NewBookService(bookRepo repository.BookRepository) BookService {
	return &bookService{bookRepo: bookRepo}
}

func (s *bookService) List(keyword string) ([]model.Book, error) {
	return s.bookRepo.List(keyword)
}

func (s *bookService) Create(input BookInput) (*model.Book, error) {
	if input.Title == "" || input.Author == "" {
		return nil, ErrInvalidBook
	}
	if input.Stock < 0 {
		return nil, ErrInvalidStock
	}

	book := &model.Book{
		Title:      input.Title,
		Author:     input.Author,
		Stock:      input.Stock,
		Published:  input.Categorise,
		Categorise: input.Categorise,
	}

	if err := s.bookRepo.Create(book); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrbookExists
		}
		return nil, err
	}
	return book, nil
}

func (s *bookService) Update(id uint, input BookInput) (*model.Book, error) {
	if input.Title == "" || input.Author == "" {
		return nil, ErrInvalidBook
	}
	if input.Stock < 0 {
		return nil, ErrInvalidStock
	}

	book, err := s.bookRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBookNotFound
		}
		return nil, err
	}

	book.Title = input.Title
	book.Author = input.Author
	book.Stock = input.Stock
	book.Published = input.Published
	book.Categorise = input.Categorise
	if err := s.bookRepo.Update(book); err != nil {
		return nil, err
	}
	return book, nil
}

func (s *bookService) Delete(id uint) error {
	if _, err := s.bookRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrBookNotFound
		}
		return err
	}
	return s.bookRepo.Delete(id)
}
