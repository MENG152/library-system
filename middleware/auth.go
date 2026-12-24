package middleware

import (
	"errors"
	"library_system/model"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// 校验JWT
func AuthMiddleware(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未登录",
			})
			return
		}

		tokenStr := strings.TrimPrefix(auth, "Bearer ") //Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
		tokenStr = strings.TrimSpace(tokenStr)

		claims, err := ParseToken(tokenStr, secret)
		if err != nil {
			// 区分过期和其他错误
			if errors.Is(err, jwt.ErrTokenExpired) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"code":    401,
					"message": "登录已过期，请重新登录",
				})
				return
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "无效的 token",
			})
			return
		}

		// 把用户信息放进上下文，后面的 Controller 可以直接取
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)

		//把请求交给后面的controller
		c.Next()
	}
}

// 解析Token
func ParseToken(tokenStr string, secret []byte) (*Claims, error) {
	claims := &Claims{} //创建一个 `Claims` 结构体对象，并取得它的指针。
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("签名算法错误")
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}

	return claims, nil
}

// 判断用户身份
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("role")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未登录",
			})
			return
		}

		role, ok := roleVal.(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "格式错误",
			})
			return
		}

		if role != model.RoleAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "无管理员权限",
			})
			return
		}

		c.Next()
	}
}
