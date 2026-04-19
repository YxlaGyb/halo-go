package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/models"
)

type PostRequest struct {
	Title       string `json:"title" binding:"required"`
	Slug        string `json:"slug"`
	Content     string `json:"content" binding:"required"`
	Status      string `json:"status"`
	Thumbnail   string `json:"thumbnail"`
	Summary     string `json:"summary"`
	IsTop       bool   `json:"is_top"`
	CategoryIDs []uint `json:"category_ids"`
	TagIDs      []uint `json:"tag_ids"`
}

type HaloPostRequest struct {
	Post HaloPostBody `json:"post"`
}

type HaloPostBody struct {
	APIVersion string            `json:"apiVersion"`
	Kind       string            `json:"kind"`
	Metadata   HaloPostMetadata  `json:"metadata"`
	Spec       HaloPostSpec      `json:"spec"`
}

type HaloPostMetadata struct {
	Name        string            `json:"name"`
	Annotations map[string]string `json:"annotations"`
}

type HaloPostSpec struct {
	Title        string   `json:"title"`
	Slug         string   `json:"slug"`
	Cover        string   `json:"cover"`
	AllowComment bool     `json:"allowComment"`
	Deleted      bool     `json:"deleted"`
	Publish      bool     `json:"publish"`
	Pinned       bool     `json:"pinned"`
	Priority     int      `json:"priority"`
	Visible      string   `json:"visible"`
	Excerpt      HaloExcerpt `json:"excerpt"`
	Categories   []string `json:"categories"`
	Tags         []string `json:"tags"`
}

type HaloExcerpt struct {
	AutoGenerate bool   `json:"autoGenerate"`
	Raw          string `json:"raw"`
}

type PostListQuery struct {
	Page          int    `form:"page"`
	PageSize      int    `form:"size"`
	Status        string `form:"status"`
	Search        string `form:"keyword"`
	SortBy        string `form:"sort_by"`
	Order         string `form:"order"`
	FieldSelector string `form:"fieldSelector"`
	LabelSelector string `form:"labelSelector"`
}

func CreatePost(c *gin.Context) {
	// Try to parse Halo format first
	var haloReq HaloPostRequest
	if err := c.ShouldBindJSON(&haloReq); err == nil && haloReq.Post.Spec.Title != "" {
		// Halo format request
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		status := "DRAFT"
		if haloReq.Post.Spec.Publish {
			status = "PUBLISHED"
		}

		post := models.Post{
			Title:     haloReq.Post.Spec.Title,
			Slug:      haloReq.Post.Spec.Slug,
			Content:   "",
			Status:    status,
			UserID:    userID.(uint),
			Thumbnail: haloReq.Post.Spec.Cover,
			Summary:   haloReq.Post.Spec.Excerpt.Raw,
			IsTop:     haloReq.Post.Spec.Pinned,
		}

		if err := db.Create(&post).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create post"})
			return
		}

		snap, err := CreatePostSnapshot(post.ID, post.Content, userID.(uint))
		if err == nil && snap != nil {
			post.HeadSnapshotID = &snap.ID
			db.Save(&post)
		}

		if post.Status == "PUBLISHED" && snap != nil {
			db.Model(&post).Update("release_snapshot_id", snap.ID)
			post.ReleaseSnapshotID = &snap.ID
		}

		db.Preload("Categories").Preload("Tags").First(&post, post.ID)

		haloPost := convertToHaloPost(post)
		c.JSON(http.StatusOK, haloPost)
		return
	}

	// Fallback to simple format
	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	if req.Status == "" {
		req.Status = "DRAFT"
	}

	if req.Status != "DRAFT" && req.Status != "PUBLISHED" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status, must be DRAFT or PUBLISHED"})
		return
	}

	post := models.Post{
		Title:     req.Title,
		Slug:      req.Slug,
		Content:   req.Content,
		Status:    req.Status,
		UserID:    userID.(uint),
		Thumbnail: req.Thumbnail,
		Summary:   req.Summary,
		IsTop:     req.IsTop,
	}

	if len(req.CategoryIDs) > 0 {
		var categories []models.Category
		if err := db.Where("id IN ?", req.CategoryIDs).Find(&categories).Error; err == nil {
			post.Categories = categories
		}
	}

	if len(req.TagIDs) > 0 {
		var tags []models.Tag
		if err := db.Where("id IN ?", req.TagIDs).Find(&tags).Error; err == nil {
			post.Tags = tags
		}
	}

	if err := db.Create(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create post"})
		return
	}

	snap, err := CreatePostSnapshot(post.ID, post.Content, userID.(uint))
	if err == nil && snap != nil {
		post.HeadSnapshotID = &snap.ID
		db.Save(&post)
	}

	if post.Status == "PUBLISHED" && snap != nil {
		db.Model(&post).Update("release_snapshot_id", snap.ID)
		post.ReleaseSnapshotID = &snap.ID
	}

	db.Preload("Categories").Preload("Tags").First(&post, post.ID)

	haloPost := map[string]interface{}{
		"apiVersion": "content.halo.run/v1alpha1",
		"kind":       "Post",
		"metadata": map[string]interface{}{
			"name":              strconv.FormatUint(uint64(post.ID), 10),
			"version":           post.ID,
			"creationTimestamp": post.CreatedAt.Format(time.RFC3339),
			"labels": map[string]string{
				"content.halo.run/deleted": "false",
			},
		},
		"spec": map[string]interface{}{
			"title":        post.Title,
			"slug":         post.Slug,
			"publish":      post.Status == "PUBLISHED",
			"cover":        post.Thumbnail,
			"allowComment": true,
			"deleted":      false,
			"pinned":       post.IsTop,
			"priority":     0,
			"excerpt": map[string]interface{}{
				"autoGenerate": true,
				"raw":          post.Summary,
			},
			"headSnapshot":    ptrToString(post.HeadSnapshotID),
			"releaseSnapshot": ptrToString(post.ReleaseSnapshotID),
			"template":        "",
			"visible":         "PUBLIC",
			"owner":           strconv.FormatUint(uint64(post.UserID), 10),
			"categories":      []string{},
			"tags":            []string{},
		},
		"status": map[string]interface{}{
			"permalink":      "",
			"contributors":   []string{},
			"inProgress":     false,
			"viewCount":      post.Visits,
			"likeCount":      0,
			"commentCount":   0,
			"upvoteCount":    0,
			"lastModifyTime": post.UpdatedAt.Format(time.RFC3339),
			"phase":          "DRAFT",
			"conditions":     []interface{}{},
		},
	}

	c.JSON(http.StatusCreated, haloPost)
}

func GetPost(c *gin.Context) {
	id, err := parseIDFromParam(c, "id")
	if err != nil {
		id, err = parseIDFromParam(c, "name")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
			return
		}
	}

	var post models.Post
	if err := db.Preload("Categories").Preload("Tags").Preload("User").First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get post"})
		}
		return
	}

	if post.ReleaseSnapshotID != nil {
		content, err := GetReleaseSnapshotContent("Post", strconv.FormatUint(uint64(post.ID), 10))
		if err == nil && content != "" {
			post.Content = content
		}
	}

	haloPost := convertToHaloPost(post)
	c.JSON(http.StatusOK, haloPost)
}

func ListPosts(c *gin.Context) {
	var query PostListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.PageSize = 10
	}

	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = 10
	}

	offset := (query.Page - 1) * query.PageSize

	dbQuery := db.Model(&models.Post{})

	if query.Status != "" {
		dbQuery = dbQuery.Where("status = ?", query.Status)
	}

	if query.Search != "" {
		dbQuery = dbQuery.Where("title LIKE ? OR content LIKE ?", "%"+query.Search+"%", "%"+query.Search+"%")
	}

	fieldSelectors := c.QueryArray("fieldSelector")
	for _, fs := range fieldSelectors {
		if slug := parseFieldSelectorSlug(fs); slug != "" {
			dbQuery = dbQuery.Where("slug = ?", slug)
		}
		if excludeName := parseFieldSelectorExcludeName(fs); excludeName != "" {
			if id, err := strconv.ParseUint(excludeName, 10, 64); err == nil {
				dbQuery = dbQuery.Where("id != ?", id)
			}
		}
	}

	if query.FieldSelector != "" {
		if slug := parseFieldSelectorSlug(query.FieldSelector); slug != "" {
			dbQuery = dbQuery.Where("slug = ?", slug)
		}
		if excludeName := parseFieldSelectorExcludeName(query.FieldSelector); excludeName != "" {
			if id, err := strconv.ParseUint(excludeName, 10, 64); err == nil {
				dbQuery = dbQuery.Where("id != ?", id)
			}
		}
	}

	labelSelectors := c.QueryArray("labelSelector")
	for _, ls := range labelSelectors {
		if isDeleted := parseLabelSelectorDeleted(ls); isDeleted != nil {
			if !*isDeleted {
				dbQuery = dbQuery.Where("deleted = ?", false)
			}
		}
	}

	if query.LabelSelector != "" {
		if isDeleted := parseLabelSelectorDeleted(query.LabelSelector); isDeleted != nil {
			if !*isDeleted {
				dbQuery = dbQuery.Where("deleted = ?", false)
			}
		}
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count posts"})
		return
	}

	sortColumn := "created_at"
	if query.SortBy != "" {
		validColumns := map[string]bool{"id": true, "title": true, "created_at": true, "updated_at": true, "visits": true, "is_top": true}
		if validColumns[query.SortBy] {
			sortColumn = query.SortBy
		}
	}

	sortOrder := "desc"
	if query.Order == "asc" {
		sortOrder = "asc"
	}

	var posts []models.Post
	if err := dbQuery.Preload("Categories").Preload("Tags").Preload("User").
		Order(sortColumn + " " + sortOrder).
		Limit(query.PageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list posts"})
		return
	}

	items := make([]map[string]interface{}, len(posts))
	for i, post := range posts {
		ownerName := strconv.FormatUint(uint64(post.UserID), 10)
		ownerDisplayName := ownerName
		ownerAvatar := ""
		if post.User.ID != 0 {
			ownerDisplayName = post.User.Nickname
			if ownerDisplayName == "" {
				ownerDisplayName = post.User.Username
			}
			ownerAvatar = post.User.Avatar
		}

		phase := "DRAFT"
		if post.Status == "PUBLISHED" {
			phase = "PUBLISHED"
		}

		publishTime := ""
		if post.Status == "PUBLISHED" {
			publishTime = post.CreatedAt.Format(time.RFC3339)
		}

		items[i] = map[string]interface{}{
			"post": map[string]interface{}{
				"apiVersion": "content.halo.run/v1alpha1",
				"kind":       "Post",
				"metadata": map[string]interface{}{
					"name":              strconv.FormatUint(uint64(post.ID), 10),
					"version":           post.ID,
					"creationTimestamp": post.CreatedAt.Format(time.RFC3339),
					"deletionTimestamp": nil,
					"labels": map[string]string{
						"content.halo.run/deleted": "false",
					},
				},
				"spec": map[string]interface{}{
					"title":        post.Title,
					"slug":         post.Slug,
					"publish":      post.Status == "PUBLISHED",
					"publishTime":  publishTime,
					"cover":        post.Thumbnail,
					"allowComment": true,
					"deleted":      false,
					"pinned":       post.IsTop,
					"priority":     0,
					"excerpt": map[string]interface{}{
						"autoGenerate": true,
						"raw":          post.Summary,
					},
					"headSnapshot":    ptrToString(post.HeadSnapshotID),
					"releaseSnapshot": ptrToString(post.ReleaseSnapshotID),
					"template":        "",
					"visible":         "PUBLIC",
					"owner":           ownerName,
					"categories":      []string{},
					"tags":            []string{},
				},
				"status": map[string]interface{}{
					"permalink":      "",
					"contributors":   []string{},
					"inProgress":     false,
					"viewCount":      post.Visits,
					"likeCount":      0,
					"commentCount":   0,
					"upvoteCount":    0,
					"lastModifyTime": post.UpdatedAt.Format(time.RFC3339),
					"phase":          phase,
					"conditions":     []interface{}{},
				},
			},
			"contributors": []interface{}{},
			"owner": map[string]interface{}{
				"name":        ownerName,
				"displayName": ownerDisplayName,
				"avatar":      ownerAvatar,
			},
			"stats": map[string]interface{}{
				"visit":          post.Visits,
				"upvote":         0,
				"totalComment":   0,
				"approvedComment": 0,
			},
			"categories": []interface{}{},
			"tags":       []interface{}{},
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items":       items,
		"first":       query.Page == 1,
		"last":        (int64(query.Page)*int64(query.PageSize) >= total),
		"hasNext":     (int64(query.Page)*int64(query.PageSize) < total),
		"hasPrevious": query.Page > 1,
		"page":        query.Page,
		"size":        query.PageSize,
		"total":       total,
		"totalPages":  (total + int64(query.PageSize) - 1) / int64(query.PageSize),
	})
}

func UpdatePost(c *gin.Context) {
	id, err := parseIDFromParam(c, "id")
	if err != nil {
		id, err = parseIDFromParam(c, "name")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
			return
		}
	}

	var post models.Post
	if err := db.First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get post"})
		}
		return
	}

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	type PostRequest struct {
		Metadata struct {
			Name        string            `json:"name"`
			Version     int               `json:"version"`
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
		Spec struct {
			Title           string   `json:"title"`
			Slug            string   `json:"slug"`
			Publish         bool     `json:"publish"`
			Cover           string   `json:"cover"`
			HeadSnapshot    string   `json:"headSnapshot"`
			ReleaseSnapshot string   `json:"releaseSnapshot"`
			BaseSnapshot    string   `json:"baseSnapshot"`
			Visible         string   `json:"visible"`
			Pinned          *bool    `json:"pinned"`
		} `json:"spec"`
		Status interface{} `json:"status"`
	}

	var req PostRequest
	if err := json.Unmarshal(bodyBytes, &req); err == nil {
		if req.Spec.Title != "" {
			post.Title = req.Spec.Title
		}
		if req.Spec.Slug != "" {
			post.Slug = req.Spec.Slug
		}
		if req.Spec.Cover != "" {
			post.Thumbnail = req.Spec.Cover
		}
		if req.Spec.Publish {
			post.Status = "PUBLISHED"
		}
		if req.Spec.Pinned != nil {
			post.IsTop = *req.Spec.Pinned
		}
	} else {
		type SimplePostRequest struct {
			Spec struct {
				Title   string `json:"title"`
				Slug    string `json:"slug"`
				Publish bool   `json:"publish"`
				Cover   string `json:"cover"`
				Visible string `json:"visible"`
			} `json:"spec"`
		}
		var simpleReq SimplePostRequest
		if err := json.Unmarshal(bodyBytes, &simpleReq); err == nil {
			if simpleReq.Spec.Title != "" {
				post.Title = simpleReq.Spec.Title
			}
			if simpleReq.Spec.Slug != "" {
				post.Slug = simpleReq.Spec.Slug
			}
			if simpleReq.Spec.Cover != "" {
				post.Thumbnail = simpleReq.Spec.Cover
			}
			if simpleReq.Spec.Publish {
				post.Status = "PUBLISHED"
			}
		}
	}

	if err := db.Save(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update post"})
		return
	}

	userID, _ := c.Get("user_id")
	snap, err := CreatePostSnapshot(post.ID, post.Content, userID.(uint))
	if err == nil && snap != nil {
		post.HeadSnapshotID = &snap.ID
		db.Save(&post)
	}

	if post.Status == "PUBLISHED" && snap != nil {
		db.Model(&post).Update("release_snapshot_id", snap.ID)
		post.ReleaseSnapshotID = &snap.ID
	}

	db.Preload("Categories").Preload("Tags").Preload("User").First(&post, post.ID)

	phase := "DRAFT"
	if post.Status == "PUBLISHED" {
		phase = "PUBLISHED"
	}

	publishTime := ""
	if post.Status == "PUBLISHED" {
		publishTime = post.CreatedAt.Format(time.RFC3339)
	}

	haloPost := map[string]interface{}{
		"apiVersion": "content.halo.run/v1alpha1",
		"kind":       "Post",
		"metadata": map[string]interface{}{
			"name":              strconv.FormatUint(uint64(post.ID), 10),
			"version":           post.ID,
			"creationTimestamp": post.CreatedAt.Format(time.RFC3339),
			"deletionTimestamp": nil,
			"labels": map[string]string{
				"content.halo.run/deleted": "false",
			},
		},
		"spec": map[string]interface{}{
			"title":        post.Title,
			"slug":         post.Slug,
			"publish":      post.Status == "PUBLISHED",
			"publishTime":  publishTime,
			"cover":        post.Thumbnail,
			"allowComment": true,
			"deleted":      false,
			"pinned":       post.IsTop,
			"priority":     0,
			"excerpt": map[string]interface{}{
				"autoGenerate": true,
				"raw":          post.Summary,
			},
			"headSnapshot":    ptrToString(post.HeadSnapshotID),
			"releaseSnapshot": ptrToString(post.ReleaseSnapshotID),
			"template":        "",
			"visible":         "PUBLIC",
			"owner":           strconv.FormatUint(uint64(post.UserID), 10),
			"categories":      []string{},
			"tags":            []string{},
		},
		"status": map[string]interface{}{
			"permalink":      "",
			"contributors":   []string{},
			"inProgress":     false,
			"viewCount":      post.Visits,
			"likeCount":      0,
			"commentCount":   0,
			"upvoteCount":    0,
			"lastModifyTime": post.UpdatedAt.Format(time.RFC3339),
			"phase":          phase,
			"conditions":     []interface{}{},
		},
	}

	c.JSON(http.StatusOK, haloPost)
}

func PatchPost(c *gin.Context) {
	id, err := parseIDFromParam(c, "id")
	if err != nil {
		id, err = parseIDFromParam(c, "name")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
			return
		}
	}

	var post models.Post
	if err := db.First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get post"})
		}
		return
	}

	type PatchRequest struct {
		Op    string      `json:"op"`
		Path  string      `json:"path"`
		Value interface{} `json:"value"`
	}

	var patches []PatchRequest
	if err := c.ShouldBindJSON(&patches); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for _, patch := range patches {
		switch patch.Path {
		case "/spec/deleted":
			if deleted, ok := patch.Value.(bool); ok {
				if deleted {
					db.Delete(&post)
				}
			}
		}
	}

	db.First(&post, post.ID)

	phase := "DRAFT"
	if post.Status == "PUBLISHED" {
		phase = "PUBLISHED"
	}

	haloPost := map[string]interface{}{
		"apiVersion": "content.halo.run/v1alpha1",
		"kind":       "Post",
		"metadata": map[string]interface{}{
			"name":              strconv.FormatUint(uint64(post.ID), 10),
			"version":           post.ID,
			"creationTimestamp": post.CreatedAt.Format(time.RFC3339),
			"deletionTimestamp": nil,
			"labels": map[string]string{
				"content.halo.run/deleted": "false",
			},
		},
		"spec": map[string]interface{}{
			"title":        post.Title,
			"slug":         post.Slug,
			"publish":      post.Status == "PUBLISHED",
			"cover":        post.Thumbnail,
			"allowComment": true,
			"deleted":      false,
			"pinned":       post.IsTop,
			"priority":     0,
			"excerpt": map[string]interface{}{
				"autoGenerate": true,
				"raw":          post.Summary,
			},
			"headSnapshot":    ptrToString(post.HeadSnapshotID),
			"releaseSnapshot": ptrToString(post.ReleaseSnapshotID),
			"template":        "",
			"visible":         "PUBLIC",
			"owner":           strconv.FormatUint(uint64(post.UserID), 10),
			"categories":      []string{},
			"tags":            []string{},
		},
		"status": map[string]interface{}{
			"permalink":      "",
			"contributors":   []string{},
			"inProgress":     false,
			"viewCount":      post.Visits,
			"likeCount":      0,
			"commentCount":   0,
			"upvoteCount":    0,
			"lastModifyTime": post.UpdatedAt.Format(time.RFC3339),
			"phase":          phase,
			"conditions":     []interface{}{},
		},
	}

	c.JSON(http.StatusOK, haloPost)
}

func DeletePost(c *gin.Context) {
	id, err := parseIDFromParam(c, "id")
	if err != nil {
		id, err = parseIDFromParam(c, "name")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
			return
		}
	}

	var post models.Post
	if err := db.First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get post"})
		}
		return
	}

	if err := db.Delete(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete post"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "post deleted successfully"})
}

func RecyclePost(c *gin.Context) {
	idStr := c.Param("id")
	var id uint
	if parsedID, err := strconv.ParseUint(idStr, 10, 32); err == nil {
		id = uint(parsedID)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	var post models.Post
	if err := db.First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get post"})
		}
		return
	}

	post.Deleted = true
	if err := db.Save(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to recycle post"})
		return
	}

	haloPost := map[string]interface{}{
		"apiVersion": "content.halo.run/v1alpha1",
		"kind":       "Post",
		"metadata": map[string]interface{}{
			"name":              strconv.FormatUint(uint64(post.ID), 10),
			"version":           post.ID,
			"creationTimestamp": post.CreatedAt.Format(time.RFC3339),
			"labels": map[string]string{
				"content.halo.run/deleted": "true",
			},
		},
		"spec": map[string]interface{}{
			"title":        post.Title,
			"slug":         post.Slug,
			"publish":      post.Status == "PUBLISHED",
			"cover":        post.Thumbnail,
			"allowComment": true,
			"deleted":      true,
			"pinned":       post.IsTop,
			"priority":     0,
			"excerpt": map[string]interface{}{
				"autoGenerate": true,
				"raw":          post.Summary,
			},
			"headSnapshot":    ptrToString(post.HeadSnapshotID),
			"releaseSnapshot": ptrToString(post.ReleaseSnapshotID),
			"template":        "",
			"visible":         "PUBLIC",
			"owner":           strconv.FormatUint(uint64(post.UserID), 10),
			"categories":      []string{},
			"tags":            []string{},
		},
		"status": map[string]interface{}{
			"permalink":      "",
			"contributors":   []string{},
			"inProgress":     false,
			"viewCount":      post.Visits,
			"likeCount":      0,
			"commentCount":   0,
			"upvoteCount":    0,
			"lastModifyTime": post.UpdatedAt.Format(time.RFC3339),
			"phase":          "DRAFT",
			"conditions":     []interface{}{},
		},
	}

	c.JSON(http.StatusOK, haloPost)
}

func ListPublicPosts(c *gin.Context) {
	var query PostListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		query.Page = 1
		query.PageSize = 10
	}

	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = 10
	}

	offset := (query.Page - 1) * query.PageSize

	dbQuery := db.Model(&models.Post{}).Where("status = ?", "PUBLISHED")

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count posts"})
		return
	}

	sortColumn := "created_at"
	if query.SortBy != "" {
		validColumns := map[string]bool{"id": true, "title": true, "created_at": true, "updated_at": true, "visits": true, "is_top": true}
		if validColumns[query.SortBy] {
			sortColumn = query.SortBy
		}
	}

	sortOrder := "desc"
	if query.Order == "asc" {
		sortOrder = "asc"
	}

	var posts []models.Post
	if err := dbQuery.Preload("Categories").Preload("Tags").
		Order(sortColumn + " " + sortOrder).
		Limit(query.PageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list posts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":    posts,
		"total":    total,
		"page":     query.Page,
		"pageSize": query.PageSize,
	})
}

func GetPublicPost(c *gin.Context) {
	id := c.Param("id")

	var post models.Post
	if err := db.Where("id = ? AND status = ?", id, "PUBLISHED").Preload("Categories").Preload("Tags").First(&post).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get post"})
		}
		return
	}

	c.JSON(http.StatusOK, post)
}

func ListPublicCategories(c *gin.Context) {
	var categories []models.Category

	if err := db.Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch categories"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": categories,
		"total": len(categories),
	})
}

func ListPublicTags(c *gin.Context) {
	var tags []models.Tag

	if err := db.Find(&tags).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tags"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": tags,
		"total": len(tags),
	})
}

func ListPublicPostsByCategory(c *gin.Context) {
	categoryID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var posts []models.Post
	var total int64

	dbQuery := db.Model(&models.Post{}).
		Where("status = ?", "PUBLISHED").
		Joins("JOIN post_categories ON posts.id = post_categories.post_id").
		Where("post_categories.category_id = ?", categoryID)

	dbQuery.Count(&total)

	if err := dbQuery.Preload("Categories").Preload("Tags").
		Order("posts.created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list posts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":    posts,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func PublishPost(c *gin.Context) {
	id, err := parseIDFromParam(c, "id")
	if err != nil {
		id, err = parseIDFromParam(c, "name")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
			return
		}
	}

	var post models.Post
	if err := db.Preload("User").First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get post"})
		}
		return
	}

	post.Status = "PUBLISHED"
	post.UpdatedAt = time.Now()

	if err := db.Save(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to publish post"})
		return
	}

	db.Preload("User").First(&post, post.ID)
	haloPost := convertToHaloPost(post)
	c.JSON(http.StatusOK, haloPost)
}

func UnpublishPost(c *gin.Context) {
	id, err := parseIDFromParam(c, "id")
	if err != nil {
		id, err = parseIDFromParam(c, "name")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
			return
		}
	}

	var post models.Post
	if err := db.Preload("User").First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get post"})
		}
		return
	}

	post.Status = "DRAFT"
	post.UpdatedAt = time.Now()

	if err := db.Save(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unpublish post"})
		return
	}

	db.Preload("User").First(&post, post.ID)
	haloPost := convertToHaloPost(post)
	c.JSON(http.StatusOK, haloPost)
}

func GetPostHeadContent(c *gin.Context) {
	name := c.Param("name")
	var post models.Post
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&post, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&post).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&post, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch post"})
		}
		return
	}

	content := post.Content
	rawType := "HTML"
	if post.HeadSnapshotID != nil {
		if snapshotContent, err := GetReleaseSnapshotContent("Post", strconv.FormatUint(uint64(post.ID), 10)); err == nil && snapshotContent != "" {
			content = snapshotContent
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"content": content,
		"raw":     content,
		"rawType": rawType,
	})
}

func parseFieldSelectorSlug(fieldSelector string) string {
	// Parse spec.slug=value format
	// Example: spec.slug=test-post
	if len(fieldSelector) == 0 {
		return ""
	}
	
	// Look for spec.slug= pattern
	prefix := "spec.slug="
	for i := 0; i <= len(fieldSelector)-len(prefix); i++ {
		if fieldSelector[i:i+len(prefix)] == prefix {
			start := i + len(prefix)
			end := start
			for end < len(fieldSelector) && fieldSelector[end] != ',' && fieldSelector[end] != ' ' {
				end++
			}
			return fieldSelector[start:end]
		}
	}
	return ""
}

func parseFieldSelectorExcludeName(fieldSelector string) string {
	if len(fieldSelector) == 0 {
		return ""
	}
	
	prefix := "metadata.name!="
	for i := 0; i <= len(fieldSelector)-len(prefix); i++ {
		if fieldSelector[i:i+len(prefix)] == prefix {
			start := i + len(prefix)
			end := start
			for end < len(fieldSelector) && fieldSelector[end] != ',' && fieldSelector[end] != ' ' {
				end++
			}
			return fieldSelector[start:end]
		}
	}
	return ""
}

func parseLabelSelectorDeleted(labelSelector string) *bool {
	if len(labelSelector) == 0 {
		return nil
	}
	
	deletedKey := "content.halo.run/deleted="
	for i := 0; i <= len(labelSelector)-len(deletedKey); i++ {
		if labelSelector[i:i+len(deletedKey)] == deletedKey {
			start := i + len(deletedKey)
			end := start
			for end < len(labelSelector) && labelSelector[end] != ',' && labelSelector[end] != ' ' {
				end++
			}
			value := labelSelector[start:end]
			if value == "true" {
				result := true
				return &result
			} else if value == "false" {
				result := false
				return &result
			}
		}
	}
	return nil
}

func convertToHaloPost(post models.Post) map[string]interface{} {
	ownerName := strconv.FormatUint(uint64(post.UserID), 10)
	ownerDisplayName := ownerName
	if post.User.ID != 0 {
		ownerDisplayName = post.User.Nickname
		if ownerDisplayName == "" {
			ownerDisplayName = post.User.Username
		}
	}

	phase := "DRAFT"
	if post.Status == "PUBLISHED" {
		phase = "PUBLISHED"
	}

	publishTime := ""
	if post.Status == "PUBLISHED" {
		publishTime = post.CreatedAt.Format(time.RFC3339)
	}

	return map[string]interface{}{
		"apiVersion": "content.halo.run/v1alpha1",
		"kind":       "Post",
		"metadata": map[string]interface{}{
			"name":              strconv.FormatUint(uint64(post.ID), 10),
			"version":           post.ID,
			"creationTimestamp": post.CreatedAt.Format(time.RFC3339),
			"deletionTimestamp": nil,
			"labels": map[string]string{
				"content.halo.run/deleted": "false",
			},
		},
		"spec": map[string]interface{}{
			"title":        post.Title,
			"slug":         post.Slug,
			"publish":      post.Status == "PUBLISHED",
			"publishTime":  publishTime,
			"cover":        post.Thumbnail,
			"allowComment": true,
			"deleted":      false,
			"pinned":       post.IsTop,
			"priority":     0,
			"excerpt": map[string]interface{}{
				"autoGenerate": true,
				"raw":          post.Summary,
			},
			"headSnapshot":    ptrToString(post.HeadSnapshotID),
			"releaseSnapshot": ptrToString(post.ReleaseSnapshotID),
			"template":        "",
			"visible":         "PUBLIC",
			"owner":           ownerName,
			"categories":      []string{},
			"tags":            []string{},
		},
		"status": map[string]interface{}{
			"permalink":      "",
			"contributors":   []string{},
			"inProgress":     false,
			"viewCount":      post.Visits,
			"likeCount":      0,
			"commentCount":   0,
			"upvoteCount":    0,
			"lastModifyTime": post.UpdatedAt.Format(time.RFC3339),
			"phase":          phase,
			"conditions":     []interface{}{},
		},
	}
}

func ListPublicPostsByTag(c *gin.Context) {
	tagID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var posts []models.Post
	var total int64

	dbQuery := db.Model(&models.Post{}).
		Where("status = ?", "PUBLISHED").
		Joins("JOIN post_tags ON posts.id = post_tags.post_id").
		Where("post_tags.tag_id = ?", tagID)

	dbQuery.Count(&total)

	if err := dbQuery.Preload("Categories").Preload("Tags").
		Order("posts.created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list posts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":    posts,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}
