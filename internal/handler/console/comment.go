package console

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
)

func ListComments(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	gvk := resource.GroupVersionKind{
		Group:   content.CommentGroup,
		Version: content.CommentVersion,
		Kind:    content.CommentKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(exts))
	for i, ext := range exts {
		if comment, ok := ext.(*content.Comment); ok {
			items[i] = convertCommentToHaloFormat(*comment)
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

func GetComment(c *gin.Context) {
	name := c.Param("id")

	comment := content.NewComment("")
	if err := shared.GetExtension(c.Request.Context(), name, comment); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	c.JSON(http.StatusOK, convertCommentToHaloFormat(*comment))
}

func CreateComment(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec content.CommentSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		name = uuid.New().String()
	}

	comment := content.NewComment(name)
	comment.Spec = req.Spec
	comment.Metadata.CreationTimestamp = time.Now()

	if err := shared.CreateExtension(c.Request.Context(), comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertCommentToHaloFormat(*comment))
}

func UpdateComment(c *gin.Context) {
	name := c.Param("id")

	comment := content.NewComment("")
	if err := shared.GetExtension(c.Request.Context(), name, comment); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	var req struct {
		Spec content.CommentSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comment.Spec = req.Spec

	if err := shared.UpdateExtension(c.Request.Context(), comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertCommentToHaloFormat(*comment))
}

func DeleteComment(c *gin.Context) {
	name := c.Param("id")

	gvk := resource.GroupVersionKind{
		Group:   content.CommentGroup,
		Version: content.CommentVersion,
		Kind:    content.CommentKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func CreateReply(c *gin.Context) {
	name := c.Param("id")

	comment := content.NewComment("")
	if err := shared.GetExtension(c.Request.Context(), name, comment); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	c.JSON(http.StatusOK, convertCommentToHaloFormat(*comment))
}

func convertCommentToHaloFormat(comment content.Comment) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": content.CommentGroup + "/" + content.CommentVersion,
		"kind":       content.CommentKind,
		"metadata": map[string]interface{}{
			"name":              comment.Metadata.Name,
			"creationTimestamp": comment.Metadata.CreationTimestamp,
		},
		"spec": map[string]interface{}{
			"raw":              comment.Spec.Raw,
			"content":          comment.Spec.Content,
			"owner":            comment.Spec.Owner,
			"user":             comment.Spec.User,
			"subjectRef":       comment.Spec.SubjectRef,
			"top":              comment.Spec.Top,
			"allowNotification": comment.Spec.AllowNotification,
			"approved":         comment.Spec.Approved,
		},
	}
}
