package console

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"openolah/internal/auth"
	"openolah/internal/extension/security"
	"openolah/internal/service"
)

type AuthController struct {
	userService service.UserService
}

func NewAuthController(userService service.UserService) *AuthController {
	return &AuthController{userService: userService}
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

type LegacyUserModel struct {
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

func (LegacyUserModel) TableName() string {
	return "users"
}

func (c *AuthController) Register(ctx *gin.Context) {
	var req RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}

	user, err := c.userService.CreateUser(ctx.Request.Context(), req.Username, req.Email, req.Password, nickname, "author")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	token, err := auth.GenerateToken(0, req.Username)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("SESSION", token, 86400*7, "/", "", false, true)

	ctx.JSON(http.StatusCreated, gin.H{
		"token": token,
		"user":  service.ConvertUserToHaloFormat(*user),
	})
}

func (c *AuthController) Login(ctx *gin.Context) {
	var req LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := c.userService.GetUserByUsername(ctx.Request.Context(), req.Username)
	if err != nil || user == nil {
		if DB != nil {
			var legacyUser LegacyUserModel
			if err := DB.Where("username = ?", req.Username).First(&legacyUser).Error; err == nil {
				if err := bcrypt.CompareHashAndPassword([]byte(legacyUser.Password), []byte(req.Password)); err == nil {
					c.loginSuccess(ctx, legacyUser.Username, legacyUser.Nickname, legacyUser.Email, legacyUser.Avatar, legacyUser.Role, legacyUser.CreatedAt)
					return
				}
			}
		}
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Spec.Password), []byte(req.Password)); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	roleName := user.Metadata.Labels["role"]
	if roleName == "" {
		roleName = "author"
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("SESSION", auth.GenerateTokenString(0, req.Username), 86400*7, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{
		"token": auth.GenerateTokenString(0, req.Username),
		"user":  service.ConvertUserToHaloFormat(*user),
		"roles": []gin.H{
			{
				"apiVersion": "v1alpha1",
				"kind":       "Role",
				"metadata": gin.H{
					"name": roleName,
				},
			},
		},
	})
}

func (c *AuthController) loginSuccess(ctx *gin.Context, username, nickname, email, avatar, role string, createdAt time.Time) {
	token, err := auth.GenerateToken(0, username)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("SESSION", token, 86400*7, "/", "", false, true)

	displayName := nickname
	if displayName == "" {
		displayName = username
	}

	if role == "" {
		role = "author"
	}

	loginAPIVersion := security.UserVersion
	if security.UserGroup != "" {
		loginAPIVersion = security.UserGroup + "/" + security.UserVersion
	}

	ctx.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"apiVersion": loginAPIVersion,
			"kind":       security.UserKind,
			"metadata": gin.H{
				"name":              username,
				"creationTimestamp": createdAt,
			},
			"spec": gin.H{
				"displayName": displayName,
				"email":       email,
				"avatar":      avatar,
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

func (c *AuthController) Logout(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("SESSION", "", -1, "/", "", false, true)
	ctx.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func (c *AuthController) GetServerTime(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"timestamp": time.Now().UnixMilli(),
	})
}

func Register(ctx *gin.Context) {
	defaultAuthController.Register(ctx)
}

func Login(ctx *gin.Context) {
	defaultAuthController.Login(ctx)
}

func Logout(ctx *gin.Context) {
	defaultAuthController.Logout(ctx)
}

func GetServerTime(ctx *gin.Context) {
	defaultAuthController.GetServerTime(ctx)
}

var defaultAuthController *AuthController
