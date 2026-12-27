package service

import (
	"errors"
	"library_system/model"
	"library_system/repository"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrUsernameExists      = errors.New("用户名已存在")
	ErrInvalidLogin        = errors.New("用户名或密码错误")
	ErrUsernameUnavailible = errors.New("用户名格式不正确")
	ErrPasswordUnavailable = errors.New("密码格式不正确")
)

type AuthService interface {
	Register(username string, password string) (*model.User, error)
	Login(username string, password string) (string, *model.User, error)
}

type authService struct {
	userRepo repository.UserRepository
	secret   []byte
}

func NewAuthService(userRepo repository.UserRepository, secret []byte) AuthService {
	return &authService{userRepo: userRepo, secret: secret}
}

// 注册 普通注册接口只能创建普通用户，管理员账号只有初始化的那个
func (s *authService) Register(username string, password string) (*model.User, error) {
	//用户名要去空格，防止用户复制粘贴时有空格
	username = strings.TrimSpace(username)

	if utf8.RuneCountInString(username) < 3 {
		return nil, ErrUsernameUnavailible
	}

	if len(password) < 6 || len(password) > 72 || strings.TrimSpace(password) == "" {
		return nil, ErrPasswordUnavailable
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{ //直接取地址
		Username:     username,
		PasswordHash: string(hash),
	}

	if err := s.userRepo.Create(user); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrUsernameExists
		}
		return nil, err
	}
	return user, nil
}

func (s *authService) Login(username string, password string) (string, *model.User, error) { //登录要传Token
	//判断用户是否存在
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, ErrInvalidLogin
		}
		return "", nil, err
	}

	//判断密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidLogin
	}

	token, err := s.signToken(user)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}

func (s *authService) signToken(user *model.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}
