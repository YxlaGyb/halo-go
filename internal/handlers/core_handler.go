package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/models"
)

func ListRoleBindings(c *gin.Context) {
	var bindings []models.RoleBinding
	page := parseIntQuery(c, "page", 0)
	size := parseIntQuery(c, "size", 0)

	query := db.Model(&models.RoleBinding{})
	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	if err := query.Find(&bindings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var total int64
	db.Model(&models.RoleBinding{}).Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"items": bindings,
		"total": total,
	})
}

func GetRoleBinding(c *gin.Context) {
	name := c.Param("name")

	var binding models.RoleBinding
	if err := db.Where("name = ?", name).First(&binding).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "rolebinding not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, binding)
}

func CreateRoleBinding(c *gin.Context) {
	var binding models.RoleBinding
	if err := c.ShouldBindJSON(&binding); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&binding).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, binding)
}

func UpdateRoleBinding(c *gin.Context) {
	name := c.Param("name")

	var binding models.RoleBinding
	if err := db.Where("name = ?", name).First(&binding).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "rolebinding not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&binding).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	db.First(&binding, "name = ?", name)
	c.JSON(http.StatusOK, binding)
}

func DeleteRoleBinding(c *gin.Context) {
	name := c.Param("name")

	result := db.Delete(&models.RoleBinding{}, "name = ?", name)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "rolebinding not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListConfigMaps(c *gin.Context) {
	var configMaps []models.ConfigMap
	page := parseIntQuery(c, "page", 0)
	size := parseIntQuery(c, "size", 0)

	query := db.Model(&models.ConfigMap{})
	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	if err := query.Find(&configMaps).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var total int64
	db.Model(&models.ConfigMap{}).Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"items": configMaps,
		"total": total,
	})
}

func GetConfigMap(c *gin.Context) {
	name := c.Param("name")

	var cm models.ConfigMap
	if err := db.Where("name = ?", name).First(&cm).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "configmap not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cm)
}

func CreateConfigMap(c *gin.Context) {
	var cm models.ConfigMap
	if err := c.ShouldBindJSON(&cm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&cm).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, cm)
}

func UpdateConfigMap(c *gin.Context) {
	name := c.Param("name")

	var cm models.ConfigMap
	if err := db.Where("name = ?", name).First(&cm).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "configmap not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&cm).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	db.First(&cm, "name = ?", name)
	c.JSON(http.StatusOK, cm)
}

func DeleteConfigMap(c *gin.Context) {
	name := c.Param("name")

	result := db.Delete(&models.ConfigMap{}, "name = ?", name)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "configmap not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListSecrets(c *gin.Context) {
	var secrets []models.Secret
	page := parseIntQuery(c, "page", 0)
	size := parseIntQuery(c, "size", 0)

	query := db.Model(&models.Secret{})
	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	if err := query.Find(&secrets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var total int64
	db.Model(&models.Secret{}).Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"items": secrets,
		"total": total,
	})
}

func GetSecret(c *gin.Context) {
	name := c.Param("name")

	var secret models.Secret
	if err := db.Where("name = ?", name).First(&secret).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, secret)
}

func CreateSecret(c *gin.Context) {
	var secret models.Secret
	if err := c.ShouldBindJSON(&secret); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&secret).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, secret)
}

func UpdateSecret(c *gin.Context) {
	name := c.Param("name")

	var secret models.Secret
	if err := db.Where("name = ?", name).First(&secret).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&secret).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	db.First(&secret, "name = ?", name)
	c.JSON(http.StatusOK, secret)
}

func DeleteSecret(c *gin.Context) {
	name := c.Param("name")

	result := db.Delete(&models.Secret{}, "name = ?", name)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListAnnotationSettings(c *gin.Context) {
	var settings []models.AnnotationSetting
	page := parseIntQuery(c, "page", 0)
	size := parseIntQuery(c, "size", 0)

	query := db.Model(&models.AnnotationSetting{})
	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	if err := query.Find(&settings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var total int64
	db.Model(&models.AnnotationSetting{}).Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"items": settings,
		"total": total,
	})
}

func GetAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	var setting models.AnnotationSetting
	if err := db.Where("name = ?", name).First(&setting).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "annotation setting not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, setting)
}

func CreateAnnotationSetting(c *gin.Context) {
	var setting models.AnnotationSetting
	if err := c.ShouldBindJSON(&setting); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&setting).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, setting)
}

func UpdateAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	var setting models.AnnotationSetting
	if err := db.Where("name = ?", name).First(&setting).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "annotation setting not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&setting).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	db.First(&setting, "name = ?", name)
	c.JSON(http.StatusOK, setting)
}

func DeleteAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	result := db.Delete(&models.AnnotationSetting{}, "name = ?", name)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "annotation setting not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListCounters(c *gin.Context) {
	var counters []models.Counter
	page := parseIntQuery(c, "page", 0)
	size := parseIntQuery(c, "size", 0)

	query := db.Model(&models.Counter{})
	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	if err := query.Find(&counters).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var total int64
	db.Model(&models.Counter{}).Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"items": counters,
		"total": total,
	})
}

func GetCounter(c *gin.Context) {
	kind := c.Query("kind")
	name := c.Query("name")

	var counter models.Counter
	if err := db.Where("kind = ? AND name = ?", kind, name).First(&counter).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "counter not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, counter)
}

func CreateCounter(c *gin.Context) {
	var counter models.Counter
	if err := c.ShouldBindJSON(&counter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&counter).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, counter)
}

func UpdateCounter(c *gin.Context) {
	kind := c.Query("kind")
	name := c.Query("name")

	var counter models.Counter
	if err := db.Where("kind = ? AND name = ?", kind, name).First(&counter).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "counter not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&counter).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	db.First(&counter, "kind = ? AND name = ?", kind, name)
	c.JSON(http.StatusOK, counter)
}

func DeleteCounter(c *gin.Context) {
	kind := c.Query("kind")
	name := c.Query("name")

	result := db.Delete(&models.Counter{}, "kind = ? AND name = ?", kind, name)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "counter not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListAuthProviders(c *gin.Context) {
	var providers []models.AuthProvider
	page := parseIntQuery(c, "page", 0)
	size := parseIntQuery(c, "size", 0)

	query := db.Model(&models.AuthProvider{})
	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	if err := query.Find(&providers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var total int64
	db.Model(&models.AuthProvider{}).Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"items": providers,
		"total": total,
	})
}

func GetAuthProvider(c *gin.Context) {
	name := c.Param("name")

	var provider models.AuthProvider
	if err := db.Where("name = ?", name).First(&provider).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, provider)
}

func CreateAuthProvider(c *gin.Context) {
	var provider models.AuthProvider
	if err := c.ShouldBindJSON(&provider); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&provider).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, provider)
}

func UpdateAuthProvider(c *gin.Context) {
	name := c.Param("name")

	var provider models.AuthProvider
	if err := db.Where("name = ?", name).First(&provider).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&provider).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	db.First(&provider, "name = ?", name)
	c.JSON(http.StatusOK, provider)
}

func DeleteAuthProvider(c *gin.Context) {
	name := c.Param("name")

	result := db.Delete(&models.AuthProvider{}, "name = ?", name)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func EnableAuthProvider(c *gin.Context) {
	name := c.Param("name")

	var provider models.AuthProvider
	if err := db.Where("name = ?", name).First(&provider).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	if err := db.Model(&provider).Update("enabled", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "enabled"})
}

func DisableAuthProvider(c *gin.Context) {
	name := c.Param("name")

	var provider models.AuthProvider
	if err := db.Where("name = ?", name).First(&provider).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	if err := db.Model(&provider).Update("enabled", false).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "disabled"})
}

func ListComments(c *gin.Context) {
	var comments []models.Comment
	page := parseIntQuery(c, "page", 0)
	size := parseIntQuery(c, "size", 0)

	query := db.Model(&models.Comment{})
	if postID := c.Query("post_id"); postID != "" {
		query = query.Where("post_id = ?", postID)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	if err := query.Order("created_at DESC").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var total int64
	db.Model(&models.Comment{}).Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"items": comments,
		"total": total,
	})
}

func GetComment(c *gin.Context) {
	id := c.Param("name")

	var comment models.Comment
	if err := db.First(&comment, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, comment)
}

func CreateComment(c *gin.Context) {
	var comment models.Comment
	if err := c.ShouldBindJSON(&comment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, comment)
}

func UpdateComment(c *gin.Context) {
	id := c.Param("name")

	var comment models.Comment
	if err := db.First(&comment, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&comment).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	db.First(&comment, id)
	c.JSON(http.StatusOK, comment)
}

func DeleteComment(c *gin.Context) {
	id := c.Param("name")

	result := db.Delete(&models.Comment{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func CreateReply(c *gin.Context) {
	commentName := c.Param("name")

	var parentComment models.Comment
	if err := db.Where("id = ?", commentName).First(&parentComment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	var reply models.Comment
	if err := c.ShouldBindJSON(&reply); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reply.PostID = parentComment.PostID
	reply.ParentID = &parentComment.ID

	if err := db.Create(&reply).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, reply)
}
