package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
)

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

func getUserFromDB(username string) (*UserModel, error) {
	var user UserModel
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func convertDBUserToHaloFormat(user UserModel) map[string]interface{} {
	role := user.Role
	if role == "" {
		role = "author"
	}

	displayName := user.Nickname
	if displayName == "" {
		displayName = user.Username
	}

	apiVersion := security.UserVersion
	if security.UserGroup != "" {
		apiVersion = security.UserGroup + "/" + security.UserVersion
	}

	return map[string]interface{}{
		"apiVersion": apiVersion,
		"kind":       security.UserKind,
		"metadata": map[string]interface{}{
			"name":              user.Username,
			"creationTimestamp": user.CreatedAt,
			"labels": map[string]string{
				"role":     role,
				"username": user.Username,
			},
		},
		"spec": map[string]interface{}{
			"displayName": displayName,
			"email":       user.Email,
			"avatar":      user.Avatar,
			"bio":         user.Description,
		},
	}
}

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

func buildUserRoleObject(roleName string) map[string]interface{} {
	role, err := getRoleFromExtension(roleName)
	if err != nil || role == nil {
		return map[string]interface{}{
			"apiVersion": "v1alpha1",
			"kind":       "Role",
			"metadata": map[string]interface{}{
				"name": roleName,
			},
		}
	}
	
	return map[string]interface{}{
		"apiVersion": "v1alpha1",
		"kind":       "Role",
		"metadata": map[string]interface{}{
			"name":        role.Metadata.Name,
			"labels":      role.Metadata.GetLabels(),
			"annotations": role.Metadata.GetAnnotations(),
		},
	}
}

func getRoleFromExtension(name string) (*security.Role, error) {
	ctx := context.Background()
	return getRole(ctx, name)
}

func buildListedUser(user UserModel) map[string]interface{} {
	roleName := user.Role
	if roleName == "" {
		roleName = "author"
	}
	return map[string]interface{}{
		"user":  convertDBUserToHaloFormat(user),
		"roles": []interface{}{buildUserRoleObject(roleName)},
	}
}

func ListUsers(c *gin.Context) {
	page := parseIntQuery(c, "page", 1)
	pageSize := parseIntQuery(c, "size", 100)

	var users []UserModel
	var total int64

	if err := db.Model(&UserModel{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch users"})
		return
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch users"})
		return
	}

	items := make([]interface{}, len(users))
	for i, user := range users {
		items[i] = buildListedUser(user)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	hasNext := int64(page*pageSize) < total
	hasPrevious := page > 1

	c.JSON(http.StatusOK, gin.H{
		"items":       items,
		"total":       total,
		"page":        page,
		"size":        pageSize,
		"first":       page == 1,
		"last":        !hasNext,
		"hasNext":     hasNext,
		"hasPrevious": hasPrevious,
		"hasNextPage": hasNext,
		"hasPrevPage": hasPrevious,
		"totalPages":  totalPages,
	})
}

func GetUser(c *gin.Context) {
	name := c.Param("id")

	user, err := getUserFromDB(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, buildListedUser(*user))
}

func GetCurrentUser(c *gin.Context) {
	username, exists := c.Get("username")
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

	user, err := getUserFromDB(username.(string))
	if err != nil {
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

	role := user.Role
	if role == "" {
		role = "author"
	}

	roleObj := buildUserRoleObject(role)

	c.JSON(http.StatusOK, gin.H{
		"user":  convertDBUserToHaloFormat(*user),
		"roles": []interface{}{roleObj},
	})
}

func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
	user.Metadata.Labels["role"] = role
	user.Metadata.Labels["username"] = req.Username

	if err := createExtension(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, convertUserToHaloFormat(*user))
}

func UpdateUser(c *gin.Context) {
	name := c.Param("id")

	user, err := getUser(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Nickname != "" {
		user.Spec.DisplayName = req.Nickname
	}
	if req.Email != "" {
		user.Spec.Email = req.Email
	}
	if req.Avatar != "" {
		user.Spec.Avatar = req.Avatar
	}
	if req.Role != "" {
		user.Metadata.Labels["role"] = req.Role
	}

	if err := updateExtension(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertUserToHaloFormat(*user))
}

func DeleteUser(c *gin.Context) {
	name := c.Param("id")

	gvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
}

func UpdatePassword(c *gin.Context) {
	name := c.Param("id")

	currentUsername, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	user, err := getUser(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	username := user.Metadata.Labels["username"]
	if username != currentUsername.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "you can only change your own password"})
		return
	}

	var req UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Spec.Password), []byte(req.OldPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "incorrect old password"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	user.Spec.Password = string(hashedPassword)

	if err := updateExtension(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password updated successfully"})
}

func GetUserPermissions(c *gin.Context) {
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusOK, gin.H{
			"roles":         []interface{}{},
			"permissions":   []interface{}{},
			"uiPermissions": []string{},
		})
		return
	}

	user, err := getUserFromDB(username.(string))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"roles":         []interface{}{},
			"permissions":   []interface{}{},
			"uiPermissions": []string{},
		})
		return
	}

	roleName := user.Role
	if roleName == "" {
		roleName = "author"
	}

	if roleName == "super-role" {
		roleObj := buildUserRoleObject(roleName)
		c.JSON(http.StatusOK, gin.H{
			"roles":         []interface{}{roleObj},
			"permissions":   []interface{}{roleObj},
			"uiPermissions": []string{"*"},
		})
		return
	}

	role, err := getRole(c.Request.Context(), roleName)
	uiPermissions := []string{}
	if err == nil && role != nil {
		annotations := role.Metadata.GetAnnotations()
		if uiPermsStr, ok := annotations["rbac.authorization.halo.run/ui-permissions"]; ok {
			var perms []string
			if err := json.Unmarshal([]byte(uiPermsStr), &perms); err == nil {
				uiPermissions = perms
			}
		}
	}

	roleObj := buildUserRoleObject(roleName)
	c.JSON(http.StatusOK, gin.H{
		"roles":         []interface{}{roleObj},
		"permissions":   []interface{}{roleObj},
		"uiPermissions": uiPermissions,
	})
}

func convertUserToHaloFormat(user security.User) map[string]interface{} {
	username := user.Metadata.Labels["username"]
	if username == "" {
		username = user.Metadata.Name
	}

	role := user.Metadata.Labels["role"]
	if role == "" {
		role = "author"
	}

	apiVersion := security.UserVersion
	if security.UserGroup != "" {
		apiVersion = security.UserGroup + "/" + security.UserVersion
	}

	return map[string]interface{}{
		"apiVersion": apiVersion,
		"kind":       security.UserKind,
		"metadata": map[string]interface{}{
			"name":              username,
			"creationTimestamp": user.Metadata.CreationTimestamp,
			"labels":            user.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"displayName": user.Spec.DisplayName,
			"email":       user.Spec.Email,
			"avatar":      user.Spec.Avatar,
			"bio":         user.Spec.Bio,
		},
	}
}
