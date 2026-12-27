package controller

import (
	"errors"
	"library_system/service"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BorrowController struct {
	borrowService service.BorrowService
}

func NewBorrowController(borrowService service.BorrowService) *BorrowController {
	return &BorrowController{borrowService: borrowService}
}

type borrowRequest struct {
	BookID uint `json:"book_id" binding:"required"` //`json` 标签负责 JSON 字段映射，`binding` 标签负责参数校验
}

type returnRequest struct {
	BookID uint `json:"book_id" binding:"required"`
}

func (ctrl *BorrowController) Borrow(c *gin.Context) {
	//检查用户ID是否正确
	user_ID, ok := getUserID(c)
	if !ok {
		return
	}
	//获取响应体信息
	var req borrowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "参数错误：" + err.Error()})
		return
	}

	//调用Service
	if err := ctrl.borrowService.Borrow(user_ID, req.BookID); err != nil {
		respondBorrowError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "借书成功"})
}

func (ctrl *BorrowController) Return(c *gin.Context) {
	user_ID, ok := getUserID(c)
	if !ok {
		return
	}
	var req returnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "参数错误：" + err.Error()}) //这个err是前端传来的数据错误，可以直接传给前端
		return
	}

	if err := ctrl.borrowService.Return(user_ID, req.BookID); err != nil {
		respondBorrowError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "还书成功"})
}

func (ctrl *BorrowController) ListMy(c *gin.Context) {
	user_ID, ok := getUserID(c)
	if !ok {
		return
	}
	records, err := ctrl.borrowService.ListMyRecords(user_ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "查询借阅记录失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": records})
}

func respondBorrowError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrBookNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	case errors.Is(err, service.ErrBookUnavailable):
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	case errors.Is(err, service.ErrAlreadyBorrowed):
		c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
	case errors.Is(err, service.ErrBorrowRecordMissing):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	default:
		log.Printf("internal error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "服务器错误"})
	}
}

func getUserID(c *gin.Context) (uint, bool) {
	user, _ := c.Get("user_id")
	ID, ok := user.(uint) //从接口里取出相应类型的值
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "用户信息错误"})
		return ID, false
	}
	return ID, true
}
