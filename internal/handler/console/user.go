package console

import (
	"fmt"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/handler/shared"
	"openolah/internal/media"
	"openolah/internal/service"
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

type UserController struct {
	userService service.UserService
}

func NewUserController(userService service.UserService) *UserController {
	return &UserController{userService: userService}
}

func (c *UserController) ListUsers(ctx *gin.Context) {
	page := shared.ParseIntQuery(ctx, "page", 1)
	pageSize := shared.ParseIntQuery(ctx, "size", 100)

	users, total, err := c.userService.ListUsers(ctx.Request.Context(), resource.ListOptions{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil || len(users) == 0 {
		if DB != nil {
			var legacyUsers []LegacyUserModel
			var legacyTotal int64
			DB.Model(&LegacyUserModel{}).Count(&legacyTotal)
			offset := (page - 1) * pageSize
			if err := DB.Offset(offset).Limit(pageSize).Find(&legacyUsers).Error; err == nil && len(legacyUsers) > 0 {
				items := make([]interface{}, len(legacyUsers))
				for i, u := range legacyUsers {
					roleName := u.Role
					if roleName == "" {
						roleName = "author"
					}
					role, _ := c.userService.GetRole(ctx.Request.Context(), roleName)
					items[i] = buildListedUserFromLegacy(u, role)
				}
				totalPages := int(legacyTotal) / pageSize
				if int(legacyTotal)%pageSize > 0 {
					totalPages++
				}
				hasNext := int64(page*pageSize) < legacyTotal
				hasPrevious := page > 1
				ctx.JSON(http.StatusOK, gin.H{
					"items":       items,
					"total":       legacyTotal,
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
				return
			}
		}
	}

	items := make([]interface{}, len(users))
	for i, user := range users {
		roleName := user.Metadata.Labels["role"]
		if roleName == "" {
			roleName = "author"
		}
		role, _ := c.userService.GetRole(ctx.Request.Context(), roleName)
		items[i] = service.BuildListedUser(user, role)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	hasNext := int64(page*pageSize) < total
	hasPrevious := page > 1

	ctx.JSON(http.StatusOK, gin.H{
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

func (c *UserController) GetUser(ctx *gin.Context) {
	name := ctx.Param("id")

	user, err := c.userService.GetUser(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	roleName := user.Metadata.Labels["role"]
	if roleName == "" {
		roleName = "author"
	}
	role, _ := c.userService.GetRole(ctx.Request.Context(), roleName)

	ctx.JSON(http.StatusOK, service.BuildListedUser(*user, role))
}

func (c *UserController) GetCurrentUser(ctx *gin.Context) {
	username, exists := ctx.Get("username")
	if !exists {
		c.respondAnonymousUser(ctx)
		return
	}

	user, err := c.userService.GetUserByUsername(ctx.Request.Context(), username.(string))
	if err != nil || user == nil {
		if DB != nil {
			var legacyUser LegacyUserModel
			if err := DB.Where("username = ?", username.(string)).First(&legacyUser).Error; err == nil {
				c.respondLegacyUser(ctx, legacyUser)
				return
			}
		}
		c.respondAnonymousUser(ctx)
		return
	}

	roleName := user.Metadata.Labels["role"]
	if roleName == "" {
		roleName = "author"
	}
	role, _ := c.userService.GetRole(ctx.Request.Context(), roleName)

	ctx.JSON(http.StatusOK, gin.H{
		"user":  service.ConvertUserToHaloFormat(*user),
		"roles": []interface{}{service.BuildUserRoleObject(role, roleName)},
	})
}

func (c *UserController) respondLegacyUser(ctx *gin.Context, legacyUser LegacyUserModel) {
	displayName := legacyUser.Nickname
	if displayName == "" {
		displayName = legacyUser.Username
	}

	roleName := legacyUser.Role
	if roleName == "" {
		roleName = "author"
	}

	avatarAttachmentName := ""
	if legacyUser.Avatar != "" {
		avatarAttachmentName = filepath.Base(legacyUser.Avatar)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"apiVersion": "v1alpha1",
			"kind":       "User",
			"metadata": gin.H{
				"name":              legacyUser.Username,
				"creationTimestamp": legacyUser.CreatedAt,
				"annotations": gin.H{
					"halo.run/avatar-attachment-name":    avatarAttachmentName,
					"halo.run/last-avatar-attachment-name": avatarAttachmentName,
				},
			},
			"spec": gin.H{
				"displayName": displayName,
				"email":       legacyUser.Email,
				"avatar":      legacyUser.Avatar,
				"bio":         legacyUser.Description,
			},
		},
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

func (c *UserController) respondAnonymousUser(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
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
}

func (c *UserController) CreateUser(ctx *gin.Context) {
	var req CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := c.userService.CreateUser(ctx.Request.Context(), req.Username, req.Email, req.Password, req.Nickname, req.Role)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	ctx.JSON(http.StatusCreated, service.ConvertUserToHaloFormat(*user))
}

func (c *UserController) UpdateUser(ctx *gin.Context) {
	name := ctx.Param("id")

	user, err := c.userService.GetUser(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	var req UpdateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

	if err := c.userService.UpdateUser(ctx.Request.Context(), user); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, service.ConvertUserToHaloFormat(*user))
}

func (c *UserController) DeleteUser(ctx *gin.Context) {
	name := ctx.Param("id")

	if err := c.userService.DeleteUser(ctx.Request.Context(), name); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
}

func (c *UserController) UpdatePassword(ctx *gin.Context) {
	name := ctx.Param("id")

	currentUsername, exists := ctx.Get("username")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	user, err := c.userService.GetUser(ctx.Request.Context(), name)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	username := user.Metadata.Labels["username"]
	if username != currentUsername.(string) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "you can only change your own password"})
		return
	}

	var req UpdatePasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.userService.UpdatePassword(ctx.Request.Context(), name, req.OldPassword, req.NewPassword); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "incorrect old password"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "password updated successfully"})
}

func (c *UserController) GetUserPermissions(ctx *gin.Context) {
	username, exists := ctx.Get("username")
	if !exists {
		ctx.JSON(http.StatusOK, gin.H{
			"roles":         []interface{}{},
			"permissions":   []interface{}{},
			"uiPermissions": []string{},
		})
		return
	}

	user, err := c.userService.GetUserByUsername(ctx.Request.Context(), username.(string))
	if err != nil || user == nil {
		if DB != nil {
			var legacyUser LegacyUserModel
			if err := DB.Where("username = ?", username.(string)).First(&legacyUser).Error; err == nil {
				roleName := legacyUser.Role
				if roleName == "" {
					roleName = "author"
				}
				if roleName == "super-role" {
					ctx.JSON(http.StatusOK, gin.H{
						"roles":         []interface{}{gin.H{"apiVersion": "v1alpha1", "kind": "Role", "metadata": gin.H{"name": roleName}}},
						"permissions":   []interface{}{gin.H{"apiVersion": "v1alpha1", "kind": "Role", "metadata": gin.H{"name": roleName}}},
						"uiPermissions": []string{"*"},
					})
					return
				}
				role, _ := c.userService.GetRole(ctx.Request.Context(), roleName)
				uiPermissions := service.GetUIPermissionsFromRole(role)
				ctx.JSON(http.StatusOK, gin.H{
					"roles":         []interface{}{service.BuildUserRoleObject(role, roleName)},
					"permissions":   []interface{}{service.BuildUserRoleObject(role, roleName)},
					"uiPermissions": uiPermissions,
				})
				return
			}
		}
		ctx.JSON(http.StatusOK, gin.H{
			"roles":         []interface{}{},
			"permissions":   []interface{}{},
			"uiPermissions": []string{},
		})
		return
	}

	roleName := user.Metadata.Labels["role"]
	if roleName == "" {
		roleName = "author"
	}

	if roleName == "super-role" {
		role, _ := c.userService.GetRole(ctx.Request.Context(), roleName)
		ctx.JSON(http.StatusOK, gin.H{
			"roles":         []interface{}{service.BuildUserRoleObject(role, roleName)},
			"permissions":   []interface{}{service.BuildUserRoleObject(role, roleName)},
			"uiPermissions": []string{"*"},
		})
		return
	}

	role, _ := c.userService.GetRole(ctx.Request.Context(), roleName)
	uiPermissions := service.GetUIPermissionsFromRole(role)

	ctx.JSON(http.StatusOK, gin.H{
		"roles":         []interface{}{service.BuildUserRoleObject(role, roleName)},
		"permissions":   []interface{}{service.BuildUserRoleObject(role, roleName)},
		"uiPermissions": uiPermissions,
	})
}

var defaultUserController *UserController

func ListUsers(c *gin.Context) {
	defaultUserController.ListUsers(c)
}

func CreateUser(c *gin.Context) {
	defaultUserController.CreateUser(c)
}

func GetUser(c *gin.Context) {
	defaultUserController.GetUser(c)
}

func UpdateUser(c *gin.Context) {
	defaultUserController.UpdateUser(c)
}

func DeleteUser(c *gin.Context) {
	defaultUserController.DeleteUser(c)
}

func UpdatePassword(c *gin.Context) {
	defaultUserController.UpdatePassword(c)
}

func GetUserPermissions(c *gin.Context) {
	defaultUserController.GetUserPermissions(c)
}

func GetCurrentUser(c *gin.Context) {
	defaultUserController.GetCurrentUser(c)
}

func UploadUserAvatar(c *gin.Context) {
	name := c.Param("id")
	if name == "" || name == "-" {
		username, exists := c.Get("username")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
			return
		}
		name = username.(string)
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to get file from request"})
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = mime.TypeByExtension(ext)
		if contentType == "" {
			contentType = "application/octet-stream"
		}
	}

	uploadFile := &media.UploadFile{
		Name:        header.Filename,
		Size:        header.Size,
		ContentType: contentType,
		Reader:      file,
		Extension:   ext,
	}

	relativePath, err := storage.Save(uploadFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file: " + err.Error()})
		return
	}

	var avatarURL string
	if storage != nil {
		avatarURL, _ = storage.GetURL(relativePath)
	}

	avatarAttachmentName := filepath.Base(relativePath)

	user, err := defaultUserController.userService.GetUser(c.Request.Context(), name)
	if err != nil {
		fmt.Printf("[DEBUG] GetUser error: %v, name: %s, trying legacy DB\n", err, name)
		if DB != nil {
			var legacyUser LegacyUserModel
			if err := DB.Where("username = ?", name).First(&legacyUser).Error; err == nil {
				legacyUser.Avatar = avatarURL
				if err := DB.Save(&legacyUser).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				roleName := legacyUser.Role
				if roleName == "" {
					roleName = "author"
				}
				role, _ := defaultUserController.userService.GetRole(c.Request.Context(), roleName)
				c.JSON(http.StatusOK, buildListedUserFromLegacy(legacyUser, role))
				return
			}
			fmt.Printf("[DEBUG] Legacy user not found: %v\n", err)
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	user.Spec.Avatar = avatarURL
	if user.Metadata.Annotations == nil {
		user.Metadata.Annotations = make(map[string]string)
	}
	user.Metadata.Annotations["halo.run/avatar-attachment-name"] = avatarAttachmentName
	user.Metadata.Annotations["halo.run/last-avatar-attachment-name"] = avatarAttachmentName

	if err := defaultUserController.userService.UpdateUser(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	roleName := user.Metadata.Labels["role"]
	if roleName == "" {
		roleName = "author"
	}
	role, _ := defaultUserController.userService.GetRole(c.Request.Context(), roleName)
	c.JSON(http.StatusOK, service.BuildListedUser(*user, role))
}

func buildListedUserFromLegacy(legacyUser LegacyUserModel, role *security.Role) map[string]interface{} {
	displayName := legacyUser.Nickname
	if displayName == "" {
		displayName = legacyUser.Username
	}
	roleName := legacyUser.Role
	if roleName == "" {
		roleName = "author"
	}
	return map[string]interface{}{
		"user": gin.H{
			"apiVersion": "v1alpha1",
			"kind":       "User",
			"metadata": gin.H{
				"name":              legacyUser.Username,
				"creationTimestamp": legacyUser.CreatedAt,
				"annotations": gin.H{
					"halo.run/avatar-attachment-name":    filepath.Base(legacyUser.Avatar),
					"halo.run/last-avatar-attachment-name": filepath.Base(legacyUser.Avatar),
				},
			},
			"spec": gin.H{
				"displayName": displayName,
				"email":       legacyUser.Email,
				"avatar":      legacyUser.Avatar,
				"bio":         legacyUser.Description,
			},
		},
		"roles": []interface{}{service.BuildUserRoleObject(role, roleName)},
	}
}

func DeleteUserAvatar(c *gin.Context) {
	name := c.Param("id")
	if name == "" || name == "-" {
		username, exists := c.Get("username")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
			return
		}
		name = username.(string)
	}

	user, err := defaultUserController.userService.GetUser(c.Request.Context(), name)
	if err != nil {
		if DB != nil {
			var legacyUser LegacyUserModel
			if err := DB.Where("username = ?", name).First(&legacyUser).Error; err == nil {
				legacyUser.Avatar = ""
				if err := DB.Save(&legacyUser).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				roleName := legacyUser.Role
				if roleName == "" {
					roleName = "author"
				}
				role, _ := defaultUserController.userService.GetRole(c.Request.Context(), roleName)
				c.JSON(http.StatusOK, buildListedUserFromLegacy(legacyUser, role))
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	user.Spec.Avatar = ""
	if user.Metadata.Annotations == nil {
		user.Metadata.Annotations = make(map[string]string)
	}
	delete(user.Metadata.Annotations, "halo.run/avatar-attachment-name")
	delete(user.Metadata.Annotations, "halo.run/last-avatar-attachment-name")

	if err := defaultUserController.userService.UpdateUser(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	roleName := user.Metadata.Labels["role"]
	if roleName == "" {
		roleName = "author"
	}
	role, _ := defaultUserController.userService.GetRole(c.Request.Context(), roleName)
	c.JSON(http.StatusOK, service.BuildListedUser(*user, role))
}
