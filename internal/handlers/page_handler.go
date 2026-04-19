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

func parseIDFromParam(c *gin.Context, paramName string) (uint, error) {
	idStr := c.Param(paramName)
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func convertPageToHaloFormat(page models.Page) map[string]interface{} {
	publish := page.Status == "PUBLISHED"
	visible := page.Visible
	if visible == "" {
		visible = "PUBLIC"
	}

	return map[string]interface{}{
		"apiVersion": "content.halo.run/v1alpha1",
		"kind":       "SinglePage",
		"metadata": map[string]interface{}{
			"name":              strconv.FormatUint(uint64(page.ID), 10),
			"version":           page.Version,
			"creationTimestamp": page.CreatedAt.Format(time.RFC3339),
			"labels": map[string]string{
				"content.halo.run/deleted":   "false",
				"content.halo.run/published": strconv.FormatBool(publish),
				"content.halo.run/visible":   visible,
			},
			"annotations": map[string]string{},
		},
		"spec": map[string]interface{}{
			"title":        page.Title,
			"slug":         page.Slug,
			"publish":      publish,
			"cover":        page.Thumbnail,
			"allowComment": true,
			"deleted":      false,
			"pinned":       false,
			"priority":     0,
			"excerpt": map[string]interface{}{
				"autoGenerate": true,
				"raw":          "",
			},
			"headSnapshot":    ptrToString(page.HeadSnapshotID),
			"releaseSnapshot": ptrToString(page.ReleaseSnapshotID),
			"baseSnapshot":    ptrToString(page.BaseSnapshotID),
			"template":        "",
			"visible":         visible,
			"owner":           strconv.FormatUint(uint64(page.UserID), 10),
		},
		"status": map[string]interface{}{
			"permalink":      "",
			"contributors":   []string{},
			"inProgress":     false,
			"viewCount":      page.Visits,
			"likeCount":      0,
			"commentCount":   0,
			"upvoteCount":    0,
			"lastModifyTime": page.UpdatedAt.Format(time.RFC3339),
			"phase":          getPhaseFromStatus(page.Status),
			"conditions": []map[string]interface{}{
				{
					"type":               getPhaseFromStatus(page.Status),
					"reason":             getStatusReason(page.Status),
					"message":            getMessageFromStatus(page.Status),
					"status":             "TRUE",
					"lastTransitionTime": time.Now().Format(time.RFC3339),
				},
			},
		},
	}
}

func getPhaseFromStatus(status string) string {
	switch status {
	case "PUBLISHED":
		return "PUBLISHED"
	case "DRAFT":
		return "DRAFT"
	default:
		return "DRAFT"
	}
}

func getStatusReason(status string) string {
	switch status {
	case "PUBLISHED":
		return "PublishedSuccessfully"
	default:
		return "DraftedSuccessfully"
	}
}

func getMessageFromStatus(status string) string {
	switch status {
	case "PUBLISHED":
		return "Published successfully"
	default:
		return "Drafted successfully"
	}
}

func ptrToString(ptr *uint) string {
	if ptr == nil {
		return ""
	}
	return strconv.FormatUint(uint64(*ptr), 10)
}

func ListPages(c *gin.Context) {
	var pages []models.Page

	query := db.Model(&models.Page{})

	// 处理搜索关键词
	keyword := c.Query("keyword")
	if keyword != "" {
		query = query.Where("title LIKE ?", "%"+keyword+"%")
	}

	if err := query.Find(&pages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pages"})
		return
	}

	items := make([]map[string]interface{}, len(pages))
	for i, page := range pages {
		haloPage := convertPageToHaloFormat(page)

		var user models.User
		if err := db.First(&user, page.UserID).Error; err != nil {
			user.Nickname = ""
			user.Avatar = ""
		}

		displayName := user.Nickname
		if displayName == "" {
			displayName = user.Username
		}

		items[i] = map[string]interface{}{
			"page":         haloPage,
			"contributors": []interface{}{},
			"owner": map[string]interface{}{
				"name":        strconv.FormatUint(uint64(page.UserID), 10),
				"displayName": displayName,
				"avatar":      user.Avatar,
			},
			"stats": map[string]interface{}{
				"visit":   page.Visits,
				"upvote":  0,
				"comment": 0,
				"like":    0,
			},
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items":       items,
		"first":       true,
		"last":        true,
		"hasNext":     false,
		"hasPrevious": false,
		"page":        1,
		"size":        len(items),
		"total":       len(items),
		"totalPages":  1,
	})
}

func CreatePage(c *gin.Context) {
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	type PageRequest struct {
		Page struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Spec struct {
				Title   string `json:"title"`
				Slug    string `json:"slug"`
				Publish bool   `json:"publish"`
				Cover   string `json:"cover"`
				Visible string `json:"visible"`
			} `json:"spec"`
		} `json:"page"`
		Content struct {
			Raw     string `json:"raw"`
			Content string `json:"content"`
			RawType string `json:"rawType"`
		} `json:"content"`
	}

	var req PageRequest
	var page models.Page

	if err := json.Unmarshal(bodyBytes, &req); err == nil && req.Page.Spec.Title != "" {
		page.Title = req.Page.Spec.Title
		page.Slug = req.Page.Spec.Slug
		page.Thumbnail = req.Page.Spec.Cover
		page.Visible = req.Page.Spec.Visible
		if page.Visible == "" {
			page.Visible = "PUBLIC"
		}
		// draft() 方法始终创建 DRAFT 状态，不根据 publish 字段决定
		page.Status = "DRAFT"
		if req.Content.Raw != "" {
			page.Content = req.Content.Raw
		} else if req.Content.Content != "" {
			page.Content = req.Content.Content
		}
	} else {
		if err := json.Unmarshal(bodyBytes, &page); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	userID, _ := c.Get("user_id")
	page.UserID = userID.(uint)

	if page.Slug == "" {
		page.Slug = "page-" + strconv.FormatUint(uint64(time.Now().Unix()), 10)
	}

	// 创建页面
	if err := db.Create(&page).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create page"})
		return
	}

	// 创建快照并设置 baseSnapshot 和 headSnapshot
	snap, err := CreatePageSnapshot(page.ID, page.Content, userID.(uint))
	if err == nil && snap != nil {
		page.HeadSnapshotID = &snap.ID
		page.BaseSnapshotID = &snap.ID
		// 如果是新创建且 spec.publish=true，同时设置 releaseSnapshot
		if req.Page.Spec.Publish {
			page.ReleaseSnapshotID = &snap.ID
			page.Status = "PUBLISHED"
		}
		db.Save(&page)
	}

	db.First(&page, page.ID)

	haloPage := convertPageToHaloFormat(page)
	c.JSON(http.StatusCreated, haloPage)
}

func GetPage(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准），然后尝试 id 参数
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		// 尝试用 name 作为 ID 查询
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			// 如果 name 不是数字，尝试用 slug 查询
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		// 尝试 id 参数（兼容旧路由）
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Page not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch page"})
		}
		return
	}

	if page.ReleaseSnapshotID != nil {
		content, err := GetReleaseSnapshotContent("Page", strconv.FormatUint(uint64(page.ID), 10))
		if err == nil && content != "" {
			page.Content = content
		}
	}

	haloPage := convertPageToHaloFormat(page)
	c.JSON(http.StatusOK, haloPage)
}

func UpdatePage(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Page not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch page"})
		}
		return
	}

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	type PageRequest struct {
		Metadata struct {
			Name        string            `json:"name"`
			Version     int               `json:"version"`
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
		Spec struct {
			Title           string `json:"title"`
			Slug            string `json:"slug"`
			Publish         bool   `json:"publish"`
			Cover           string `json:"cover"`
			HeadSnapshot    string `json:"headSnapshot"`
			ReleaseSnapshot string `json:"releaseSnapshot"`
			BaseSnapshot    string `json:"baseSnapshot"`
			Visible         string `json:"visible"`
		} `json:"spec"`
		Status interface{} `json:"status"`
	}

	var req PageRequest
	if err := json.Unmarshal(bodyBytes, &req); err == nil {
		if req.Spec.Title != "" {
			page.Title = req.Spec.Title
		}
		if req.Spec.Slug != "" {
			page.Slug = req.Spec.Slug
		}
		if req.Spec.Cover != "" {
			page.Thumbnail = req.Spec.Cover
		}
		if req.Spec.Visible != "" {
			page.Visible = req.Spec.Visible
		}
		if req.Spec.Publish {
			page.Status = "PUBLISHED"
		}
	} else {
		type SimplePageRequest struct {
			Spec struct {
				Title   string `json:"title"`
				Slug    string `json:"slug"`
				Publish bool   `json:"publish"`
				Cover   string `json:"cover"`
				Visible string `json:"visible"`
			} `json:"spec"`
		}
		var simpleReq SimplePageRequest
		if err := json.Unmarshal(bodyBytes, &simpleReq); err == nil {
			if simpleReq.Spec.Title != "" {
				page.Title = simpleReq.Spec.Title
			}
			if simpleReq.Spec.Slug != "" {
				page.Slug = simpleReq.Spec.Slug
			}
			if simpleReq.Spec.Cover != "" {
				page.Thumbnail = simpleReq.Spec.Cover
			}
			if simpleReq.Spec.Visible != "" {
				page.Visible = simpleReq.Spec.Visible
			}
			if simpleReq.Spec.Publish {
				page.Status = "PUBLISHED"
			}
		}
	}

	// 增加版本号（乐观锁）
	page.Version++

	if err := db.Save(&page).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update page"})
		return
	}

	db.First(&page, page.ID)

	haloPage := convertPageToHaloFormat(page)
	c.JSON(http.StatusOK, haloPage)
}

func PatchPage(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Page not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch page"})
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
					db.Delete(&page)
				}
			}
		case "/spec/visible":
			if visible, ok := patch.Value.(string); ok {
				page.Visible = visible
				page.Version++
				db.Model(&page).Updates(map[string]interface{}{
					"visible": visible,
					"version": page.Version,
				})
			}
		case "/spec/publish":
			if publish, ok := patch.Value.(bool); ok {
				if publish {
					page.Status = "PUBLISHED"
					page.Version++
					if page.HeadSnapshotID == nil {
						if page.BaseSnapshotID != nil {
							page.HeadSnapshotID = page.BaseSnapshotID
						}
					}
					if page.HeadSnapshotID != nil {
						page.ReleaseSnapshotID = page.HeadSnapshotID
					}
					db.Model(&page).Updates(map[string]interface{}{
						"status":              page.Status,
						"version":             page.Version,
						"release_snapshot_id": page.ReleaseSnapshotID,
					})
				} else {
					page.Status = "DRAFT"
					page.Version++
					db.Model(&page).Updates(map[string]interface{}{
						"status":  page.Status,
						"version": page.Version,
					})
				}
			}
		}
	}

	db.First(&page, page.ID)

	haloPage := convertPageToHaloFormat(page)
	c.JSON(http.StatusOK, haloPage)
}

func DeletePage(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var id uint

	if name != "" {
		if parsedID, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			id = uint(parsedID)
		} else {
			// 通过 slug 查找 ID
			var page models.Page
			if err := db.Where("slug = ?", name).First(&page).Error; err == nil {
				id = page.ID
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page name"})
				return
			}
		}
	} else {
		if parsedID, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			id = parsedID
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err := db.Delete(&models.Page{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete page"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func PublishPage(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Page not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch page"})
		}
		return
	}

	// Follow Halo's implementation exactly from SinglePageServiceImpl.publish()
	// spec.setPublish(true);
	// if (spec.getHeadSnapshot() == null) {
	//     spec.setHeadSnapshot(spec.getBaseSnapshot());
	// }
	// spec.setReleaseSnapshot(spec.getHeadSnapshot());
	page.Status = "PUBLISHED"
	page.Version++
	if page.HeadSnapshotID == nil {
		if page.BaseSnapshotID != nil {
			page.HeadSnapshotID = page.BaseSnapshotID
		}
	}
	if page.HeadSnapshotID != nil {
		page.ReleaseSnapshotID = page.HeadSnapshotID
	}

	if err := db.Save(&page).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to publish page"})
		return
	}

	db.First(&page, page.ID)

	haloPage := convertPageToHaloFormat(page)
	c.JSON(http.StatusOK, haloPage)
}

func GetPageHeadContent(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Page not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch page"})
		}
		return
	}

	content := page.Content
	rawType := "HTML"
	if page.HeadSnapshotID != nil {
		if snapshotContent, err := GetReleaseSnapshotContent("Page", strconv.FormatUint(uint64(page.ID), 10)); err == nil && snapshotContent != "" {
			content = snapshotContent
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"content": content,
		"raw":     content,
		"rawType": rawType,
	})
}

func GetPageReleaseContent(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Page not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch page"})
		}
		return
	}

	content := ""
	rawType := "HTML"
	if page.ReleaseSnapshotID != nil {
		if snapshotContent, err := GetReleaseSnapshotContent("Page", strconv.FormatUint(uint64(page.ID), 10)); err == nil {
			content = snapshotContent
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"content": content,
		"raw":     content,
		"rawType": rawType,
	})
}

func UpdatePageContent(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Page not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch page"})
		}
		return
	}

	type ContentRequest struct {
		Content string `json:"content"`
		Raw     string `json:"raw"`
		RawType string `json:"rawType"`
	}

	var req ContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page.Content = req.Content
	if req.Raw != "" {
		page.Content = req.Raw
	}

	userID, _ := c.Get("user_id")
	snap, err := CreatePageSnapshot(page.ID, page.Content, userID.(uint))
	if err == nil && snap != nil {
		page.HeadSnapshotID = &snap.ID
	}

	page.Version++
	if err := db.Save(&page).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update page content"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"content": page.Content,
		"raw":     page.Content,
		"rawType": req.RawType,
	})
}

func ListPageSnapshots(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		// 即使没有找到页面也返回空列表，不报错
		c.JSON(http.StatusOK, gin.H{
			"items": []map[string]interface{}{},
			"total": 0,
		})
		return
	}

	// TODO: 实现真正的快照列表查询
	items := []map[string]interface{}{}
	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": 0,
	})
}

func RevertPageContent(c *gin.Context) {
	// 优先尝试 name 参数（Halo 标准）
	name := c.Param("name")
	var page models.Page
	var err error

	if name != "" {
		if id, parseErr := strconv.ParseUint(name, 10, 32); parseErr == nil {
			err = db.First(&page, uint(id)).Error
		} else {
			err = db.Where("slug = ?", name).First(&page).Error
		}
	} else {
		if id, parseErr := parseIDFromParam(c, "id"); parseErr == nil {
			err = db.First(&page, id).Error
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page ID"})
			return
		}
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Page not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch page"})
		}
		return
	}

	// TODO: 实现真正的快照恢复逻辑
	haloPage := convertPageToHaloFormat(page)
	c.JSON(http.StatusOK, haloPage)
}
