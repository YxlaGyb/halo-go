package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"openolah/internal/models"
)

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
	Role     string `json:"role"`
}

type UpdateUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Nickname string `json:"nickname"`
	Role     string `json:"role"`
	Avatar   string `json:"avatar"`
}

func ListUsers(c *gin.Context) {
	keyword := c.Query("keyword")
	fieldSelector := c.Query("fieldSelector")
	
	var users []models.User
	query := db.Select("id, username, email, nickname, role, avatar, description, created_at, updated_at")

	if keyword != "" {
		query = query.Where("username LIKE ? OR nickname LIKE ? OR email LIKE ?", 
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	if err := query.Order("created_at DESC").Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch users"})
		return
	}

	items := make([]gin.H, 0, len(users))
	for _, user := range users {
		if fieldSelector != "" {
			if containsFieldSelector(fieldSelector, "name!="+user.Username) {
				continue
			}
			if containsFieldSelector(fieldSelector, "name!="+user.Username) {
				continue
			}
		}
		
		items = append(items, gin.H{
			"user": gin.H{
				"apiVersion": "v1alpha1",
				"kind":       "User",
				"metadata": gin.H{
					"name":              user.Username,
					"creationTimestamp": user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				},
				"spec": gin.H{
					"displayName": user.Nickname,
					"email":       user.Email,
					"avatar":      user.Avatar,
					"bio":         user.Description,
				},
				"status": gin.H{
					"registeredAt": user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				},
			},
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"first":       true,
		"hasNext":     false,
		"hasPrevious": false,
		"items":       items,
		"last":        true,
		"page":        1,
		"size":        len(items),
		"total":       len(items),
		"totalPages":  1,
	})
}

func containsFieldSelector(fieldSelector, pattern string) bool {
	return len(fieldSelector) > 0 && len(pattern) > 0 && 
		(fieldSelector == pattern || 
		 len(fieldSelector) > len(pattern) && 
		 (fieldSelector[:len(pattern)] == pattern || 
		  fieldSelector[len(fieldSelector)-len(pattern):] == pattern ||
		  containsSubstring(fieldSelector, pattern)))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var user models.User
	if err := db.Select("id, username, email, nickname, role, avatar, description, created_at, updated_at").First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusOK, gin.H{
			"user": gin.H{
				"apiVersion": "v1alpha1",
				"kind":       "User",
				"metadata": gin.H{
					"name": "anonymousUser",
				},
				"spec": gin.H{
					"displayName": "Anonymous User",
					"email":       "",
				},
			},
			"roles": []gin.H{},
		})
		return
	}

	var user models.User
	if err := db.Select("id, username, email, nickname, role, avatar, description, created_at, updated_at").First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, gin.H{
				"user": gin.H{
					"apiVersion": "v1alpha1",
					"kind":       "User",
					"metadata": gin.H{
						"name": "anonymousUser",
					},
					"spec": gin.H{
						"displayName": "Anonymous User",
						"email":       "",
					},
				},
				"roles": []gin.H{},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"apiVersion": "v1alpha1",
			"kind":       "User",
			"metadata": gin.H{
				"name":              user.Username,
				"creationTimestamp": user.CreatedAt,
			},
			"spec": gin.H{
				"displayName": user.Nickname,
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
					"name": user.Role,
				},
			},
		},
	})
}

func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var existingUser models.User
	if err := db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
		return
	}

	if err := db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email already exists"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	role := req.Role
	if role == "" {
		role = "author"
	}

	user := models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Nickname: req.Nickname,
		Role:     role,
	}

	if user.Nickname == "" {
		user.Nickname = user.Username
	}

	if err := db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"nickname":   user.Nickname,
		"role":       user.Role,
		"avatar":     user.Avatar,
		"created_at": user.CreatedAt,
	})
}

func UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := db.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}

	if req.Username != "" && req.Username != user.Username {
		var existingUser models.User
		if err := db.Where("username = ? AND id != ?", req.Username, id).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
			return
		}
		user.Username = req.Username
	}

	if req.Email != "" && req.Email != user.Email {
		var existingUser models.User
		if err := db.Where("email = ? AND id != ?", req.Email, id).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "email already exists"})
			return
		}
		user.Email = req.Email
	}

	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}

	if req.Role != "" {
		user.Role = req.Role
	}

	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"nickname":   user.Nickname,
		"role":       user.Role,
		"avatar":     user.Avatar,
		"updated_at": user.UpdatedAt,
	})
}

func DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	result := db.Delete(&models.User{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete user"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
}

func UpdatePassword(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	currentUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	if uint(currentUserID.(uint)) != uint(id) {
		c.JSON(http.StatusForbidden, gin.H{"error": "you can only change your own password"})
		return
	}

	var req UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := db.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "incorrect old password"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	user.Password = string(hashedPassword)
	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password updated successfully"})
}

func GetUserPermissions(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusOK, gin.H{
			"roles":         []interface{}{},
			"permissions":   []interface{}{},
			"uiPermissions": []string{},
		})
		return
	}

	var user models.User
	if err := db.Select("id, username, role").First(&user, userID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"roles":         []interface{}{},
			"permissions":   []interface{}{},
			"uiPermissions": []string{},
		})
		return
	}

	uiPermissions := []string{"*"}

	c.JSON(http.StatusOK, gin.H{
		"roles": []gin.H{
			{
				"apiVersion": "v1alpha1",
				"kind":       "Role",
				"metadata": gin.H{
					"name": user.Role,
				},
			},
		},
		"permissions": []gin.H{
			{
				"apiVersion": "v1alpha1",
				"kind":       "Role",
				"metadata": gin.H{
					"name": user.Role,
				},
			},
		},
		"uiPermissions": uiPermissions,
	})
}
