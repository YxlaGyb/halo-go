package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"openolah/internal/auth"
	"openolah/internal/extension/security"
)

var db *gorm.DB

func SetDB(database *gorm.DB) {
	db = database
}

type UserModel struct {
	ID          uint      `gorm:"primaryKey"`
	Username    string    `gorm:"column:username"`
	Email       string    `gorm:"column:email"`
	Password    string    `gorm:"column:password"`
	Nickname    string    `gorm:"column:nickname"`
	Avatar      string    `gorm:"column:avatar"`
	Role        string    `gorm:"column:role"`
	Description string    `gorm:"column:description"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (UserModel) TableName() string {
	return "users"
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  security.User `json:"user"`
}

func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}

	name := uuid.New().String()
	spec := security.UserSpec{
		DisplayName: nickname,
		Email:       req.Email,
		Password:    string(hashedPassword),
	}

	user := security.NewUser(name)
	user.Spec = spec
	user.Metadata.Labels["username"] = req.Username
	user.Metadata.Labels["role"] = "author"

	if err := createExtension(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	token, err := auth.GenerateToken(0, req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.SetCookie("SESSION", token, 86400*7, "/", "", false, true)

	c.JSON(http.StatusCreated, AuthResponse{
		Token: token,
		User:  *user,
	})
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user UserModel
	if err := db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token, err := auth.GenerateToken(0, req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.SetCookie("SESSION", token, 86400*7, "/", "", false, true)

	role := user.Role
	if role == "" {
		role = "author"
	}

	displayName := user.Nickname
	if displayName == "" {
		displayName = user.Username
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"apiVersion": security.UserGroup + "/" + security.UserVersion,
			"kind":       security.UserKind,
			"metadata": gin.H{
				"name":              user.Username,
				"creationTimestamp": user.CreatedAt,
			},
			"spec": gin.H{
				"displayName": displayName,
				"email":       user.Email,
				"avatar":      user.Avatar,
				"bio":         user.Description,
			},
		},
		"roles": []gin.H{
			{
				"apiVersion": "v1alpha1",
				"kind":       "Role",
				"metadata": gin.H{
					"name": role,
				},
			},
		},
	})
}

func Logout(c *gin.Context) {
	c.SetCookie("SESSION", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func GetServerTime(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"timestamp": time.Now().UnixMilli(),
	})
}
