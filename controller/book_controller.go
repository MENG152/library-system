package controller

import (
	"errors"
	"library_system/service"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BookController struct {
	bookService service.BookService
}

func NewBookController(bookService service.BookService) *BookController {
	return &BookController{bookService: bookService}
}

func (ctrl *BookController) List(c *gin.Context) {
	keyword := c.Query("keyword")
	category := c.Query("category")
	books, err := ctrl.bookService.List(keyword, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "查询图书失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": books})
}

func (ctrl *BookController) Create(c *gin.Context) {
	var req service.BookInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "参数错误：" + err.Error()})
		return
	}

	book, err := ctrl.bookService.Create(req)
	if err != nil {
		respondBookError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "图书创建成功", "data": book})
}

func (ctrl *BookController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "图书 ID 无效"})
		return
	}

	var req service.BookInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "参数错误：" + err.Error()})
		return
	}

	book, err := ctrl.bookService.Update(uint(id), req)
	if err != nil {
		respondBookError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "图书更新成功", "data": book})
}

func (ctrl *BookController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "图书 ID 无效"})
		return
	}

	if err := ctrl.bookService.Delete(uint(id)); err != nil {
		respondBookError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "图书删除成功"})
}

func respondBookError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrBookNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	case errors.Is(err, service.ErrbookExists):
		c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
	case errors.Is(err, service.ErrInvalidBook), errors.Is(err, service.ErrInvalidStock):
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	default:
		log.Printf("internal error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "服务器错误"})
	}
}
