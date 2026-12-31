package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"personal-blog/server/internal/middleware"
	"personal-blog/server/internal/model"
)

type loginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (a *App) Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请输入账号和密码")
		return
	}
	var user model.User
	if err := a.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		fail(c, http.StatusUnauthorized, "账号或密码错误")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		fail(c, http.StatusUnauthorized, "账号或密码错误")
		return
	}
	now := time.Now()
	claims := middleware.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(a.Cfg.JWTExpireHours) * time.Hour)),
			Issuer:    "personal-blog",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(a.Cfg.JWTSecret))
	if err != nil {
		fail(c, http.StatusInternalServerError, "生成 Token 失败")
		return
	}
	ok(c, gin.H{"token": signed, "user": user})
}

func (a *App) Me(c *gin.Context) {
	userID := c.GetUint("userId")
	var user model.User
	if err := a.DB.First(&user, userID).Error; err != nil {
		fail(c, http.StatusUnauthorized, "用户不存在")
		return
	}
	ok(c, user)
}
