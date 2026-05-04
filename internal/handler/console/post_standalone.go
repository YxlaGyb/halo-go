package console

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
	"openolah/internal/search"
)

type PostFieldSelector struct {
	Field    string
	Value    string
	NotEqual bool
}

func ParsePostFieldSelector(raw []string) []PostFieldSelector {
	var result []PostFieldSelector
	for _, r := range raw {
		if r == "" {
			continue
		}
		notEqual := false
		val := r
		if strings.Contains(r, "!=") {
			notEqual = true
			parts := strings.SplitN(r, "!=", 2)
			result = append(result, PostFieldSelector{
				Field:    parts[0],
				Value:    parts[1],
				NotEqual: notEqual,
			})
			continue
		}
		parts := strings.SplitN(val, "=", 2)
		if len(parts) == 2 {
			result = append(result, PostFieldSelector{
				Field: parts[0],
				Value: parts[1],
			})
		}
	}
	return result
}

func MatchPostFieldSelectors(post content.Post, selectors []PostFieldSelector) bool {
	for _, sel := range selectors {
		var actualValue string
		switch sel.Field {
		case "spec.slug":
			actualValue = post.Spec.Slug
		case "metadata.name":
			actualValue = post.Metadata.Name
		default:
			continue
		}
		if sel.NotEqual {
			if actualValue == sel.Value {
				return false
			}
		} else {
			if actualValue != sel.Value {
				return false
			}
		}
	}
	return true
}

func ListPosts(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 10),
		Labels:   shared.ParseLabelSelector(c.Query("labelSelector")),
	}

	fieldSelectorRaw := c.QueryArray("fieldSelector")
	fieldSelectors := ParsePostFieldSelector(fieldSelectorRaw)

	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userMap := getUserMap(c)

	items := make([]interface{}, 0, len(exts))
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			if !MatchPostFieldSelectors(*post, fieldSelectors) {
				continue
			}
			items = append(items, convertToListedPost(*post, userMap))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func getUserMap(c *gin.Context) map[string]*userInfo {
	userMap := make(map[string]*userInfo)

	// 从数据库查询用户信息（包括头像）
	if DB == nil {
		// DB未设置，返回空map
		return userMap
	}

	var users []struct {
		Username string
		Nickname string
		Avatar   string
	}

	if err := DB.Table("users").Select("username, nickname, avatar").Scan(&users).Error; err != nil {
		return userMap
	}

	for _, u := range users {
		displayName := u.Nickname
		if displayName == "" {
			displayName = u.Username
		}
		userMap[u.Username] = &userInfo{
			Username:    u.Username,
			DisplayName: displayName,
			Avatar:      u.Avatar,
		}
	}

	return userMap
}

func init() {
	// 确保DB变量被正确设置
	if DB != nil {
		// DB已设置
	}
}

type userInfo struct {
	Username    string
	DisplayName string
	Avatar      string
}

func convertToListedPost(post content.Post, userMap map[string]*userInfo) map[string]interface{} {
	// 获取统计信息
	stats := map[string]interface{}{
		"visit":           0,
		"upvote":          0,
		"comment":         0,
		"totalComment":    0,
		"approvedComment": 0,
	}
	if post.Status.Stats != nil {
		stats["visit"] = post.Status.Stats.Visit
		stats["upvote"] = post.Status.Stats.Upvote
		stats["comment"] = post.Status.Stats.Comment
		stats["totalComment"] = post.Status.Stats.Comment
		stats["approvedComment"] = post.Status.Stats.Comment
	}

	// 获取所有者信息（用于显示头像）
	ownerName := post.Spec.Owner
	if ownerName == "" {
		ownerName = "admin"
	}

	// 从userMap获取用户头像
	owner := buildContributor(ownerName, userMap)

	// 构建贡献者列表
	contributors := []interface{}{}
	if len(post.Status.Contributors) > 0 {
		for _, contributorName := range post.Status.Contributors {
			contributors = append(contributors, buildContributor(contributorName, userMap))
		}
	} else {
		// 如果没有贡献者，使用所有者作为默认贡献者
		contributors = append(contributors, owner)
	}

	return map[string]interface{}{
		"post": map[string]interface{}{
			"apiVersion": content.PostGroup + "/" + content.PostVersion,
			"kind":       content.PostKind,
			"metadata": map[string]interface{}{
				"name":              post.Metadata.Name,
				"creationTimestamp": post.Metadata.CreationTimestamp,
				"labels":            post.Metadata.Labels,
			},
			"spec": map[string]interface{}{
				"title":        post.Spec.Title,
				"slug":         post.Spec.Slug,
				"publish":      post.Spec.Publish,
				"publishTime":  post.Spec.PublishTime,
				"pinned":       post.Spec.Pinned,
				"categories":   post.Spec.Categories,
				"tags":         post.Spec.Tags,
				"excerpt":      post.Spec.Excerpt,
				"visible":      post.Spec.Visible,
				"allowComment": post.Spec.AllowComment,
				"owner":        post.Spec.Owner,
			},
			"status": map[string]interface{}{
				"phase":          post.Status.Phase,
				"permalink":      post.Status.Permalink,
				"commentsCount":  post.Status.CommentsCount,
				"contributors":   post.Status.Contributors,
				"lastModifyTime": post.Status.LastModifyTime,
			},
		},
		"categories":   []interface{}{},
		"tags":         []interface{}{},
		"contributors": contributors,
		"owner":        owner,
		"stats":        stats,
	}
}

func buildContributor(name string, userMap map[string]*userInfo) map[string]interface{} {
	contributor := map[string]interface{}{
		"name":        name,
		"displayName": name,
		"avatar":      nil,
	}

	if user, ok := userMap[name]; ok {
		contributor["displayName"] = user.DisplayName
		if contributor["displayName"] == "" {
			contributor["displayName"] = name
		}
		if user.Avatar != "" {
			contributor["avatar"] = user.Avatar
		}
	}

	return contributor
}

func CreatePost(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name         string `json:"name"`
			GenerateName string `json:"generateName"`
		} `json:"metadata"`
		Spec content.PostSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		if req.Metadata.GenerateName != "" {
			name = req.Metadata.GenerateName + uuid.New().String()
		} else {
			name = uuid.New().String()
		}
	}

	post := content.NewPost(name)
	post.Spec = req.Spec
	post.Metadata.CreationTimestamp = time.Now()

	if err := shared.CreateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertPostToHaloFormat(*post))
}

func GetPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func UpdatePostContentApi(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var req struct {
		Spec content.PostSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post.Spec = req.Spec

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if post.IsPublished() {
		indexPostAsync(post)
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func PatchPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	// 读取原始请求体
	body, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 尝试解析为 JSON Patch 数组格式（前端直接发送的格式）
	var patches []map[string]interface{}
	if err := json.Unmarshal(body, &patches); err == nil && len(patches) > 0 {
		// 成功解析为数组格式
		for _, patch := range patches {
			op, _ := patch["op"].(string)
			path, _ := patch["path"].(string)
			value := patch["value"]

			if op == "add" || op == "replace" {
				switch path {
				case "/spec/visible":
					if visible, ok := value.(string); ok {
						post.Spec.Visible = content.VisibleEnum(visible)
					}
				case "/spec/title":
					if title, ok := value.(string); ok {
						post.Spec.Title = title
					}
				case "/spec/publish":
					if publish, ok := value.(bool); ok {
						post.Spec.Publish = publish
					}
				}
			}
		}
	} else {
		// 尝试解析为对象格式 {jsonPatchInner: [...]}
		var req map[string]interface{}
		if err := json.Unmarshal(body, &req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 处理 JSON Patch 格式 (jsonPatchInner)
		if jsonPatchInner, ok := req["jsonPatchInner"].([]interface{}); ok {
			for _, patch := range jsonPatchInner {
				if patchMap, ok := patch.(map[string]interface{}); ok {
					op, _ := patchMap["op"].(string)
					path, _ := patchMap["path"].(string)
					value := patchMap["value"]

					if op == "add" || op == "replace" {
						switch path {
						case "/spec/visible":
							if visible, ok := value.(string); ok {
								post.Spec.Visible = content.VisibleEnum(visible)
							}
						case "/spec/title":
							if title, ok := value.(string); ok {
								post.Spec.Title = title
							}
						case "/spec/publish":
							if publish, ok := value.(bool); ok {
								post.Spec.Publish = publish
							}
						}
					}
				}
			}
		}

		// 处理普通 JSON 格式 (spec 字段)
		if spec, ok := req["spec"].(map[string]interface{}); ok {
			if title, ok := spec["title"].(string); ok {
				post.Spec.Title = title
			}
			if publish, ok := spec["publish"].(bool); ok {
				post.Spec.Publish = publish
			}
			if visible, ok := spec["visible"].(string); ok {
				post.Spec.Visible = content.VisibleEnum(visible)
			}
		}
	}

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if post.IsPublished() {
		indexPostAsync(post)
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func DeletePost(c *gin.Context) {
	id := c.Param("id")

	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), id, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func PublishPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Publish = true
	now := time.Now()
	post.Spec.PublishTime = &now
	post.Metadata.Labels[content.PostLabelPublished] = "true"

	// Set permalink
	if post.Status.Permalink == "" {
		post.Status.Permalink = fmt.Sprintf("/post/%s", post.Spec.Slug)
	}

	// Set excerpt if auto-generate is enabled
	if post.Spec.Excerpt.AutoGenerate && post.Status.Excerpt == "" {
		excerpt := generatePostExcerpt(c.Request.Context(), post)
		if excerpt != "" {
			post.Status.Excerpt = excerpt
		}
	}

	// Set phase
	post.Status.Phase = string(content.PostPhasePublished)

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	indexPostAsync(post)

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func UnpublishPost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Publish = false

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	deletePostIndexAsync(post.Metadata.Name)

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func GetPostHeadContent(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.Spec.HeadSnapshot != "" {
		snap, err := shared.GetSnapshot(c.Request.Context(), post.Spec.HeadSnapshot)
		if err == nil {
			raw := snap.Spec.RawContent
			if raw == "" || strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(raw, "<p style=\"\"></p>", ""), "<p></p>", "")) == "" {
				raw = snap.Spec.Content
			}
			c.JSON(http.StatusOK, gin.H{
				"snapshotName": post.Spec.HeadSnapshot,
				"raw":          raw,
				"content":      snap.Spec.Content,
				"rawType":      snap.Spec.RawType,
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"snapshotName": "", "raw": "", "content": "", "rawType": "HTML"})
}

func convertPostToHaloFormat(post content.Post) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": content.PostGroup + "/" + content.PostVersion,
		"kind":       content.PostKind,
		"metadata": map[string]interface{}{
			"name":              post.Metadata.Name,
			"version":           post.Metadata.Version,
			"creationTimestamp": post.Metadata.CreationTimestamp,
			"labels":            post.Metadata.Labels,
			"annotations":       post.Metadata.Annotations,
		},
		"spec": map[string]interface{}{
			"title":           post.Spec.Title,
			"slug":            post.Spec.Slug,
			"publish":         post.Spec.Publish,
			"publishTime":     post.Spec.PublishTime,
			"pinned":          post.Spec.Pinned,
			"categories":      post.Spec.Categories,
			"tags":            post.Spec.Tags,
			"excerpt":         post.Spec.Excerpt,
			"visible":         post.Spec.Visible,
			"owner":           post.Spec.Owner,
			"headSnapshot":    post.Spec.HeadSnapshot,
			"baseSnapshot":    post.Spec.BaseSnapshot,
			"releaseSnapshot": post.Spec.ReleaseSnapshot,
			"allowComment":    post.Spec.AllowComment,
			"deleted":         post.Spec.Deleted,
			"cover":           post.Spec.Cover,
			"template":        post.Spec.Template,
			"priority":        post.Spec.Priority,
		},
		"status": map[string]interface{}{
			"phase":         post.Status.Phase,
			"permalink":     post.Status.Permalink,
			"commentsCount": post.Status.CommentsCount,
		},
	}
}

func UpdatePost(c *gin.Context) {
	UpdatePostContentApi(c)
}

func RecyclePost(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	post.Spec.Deleted = true

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	deletePostIndexAsync(post.Metadata.Name)

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func GetPostReleaseContent(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	if post.Spec.ReleaseSnapshot != "" {
		snap, err := shared.GetSnapshot(c.Request.Context(), post.Spec.ReleaseSnapshot)
		if err == nil {
			c.JSON(http.StatusOK, gin.H{
				"content": snap.Spec.Content,
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"content": ""})
}

func UpdatePostContent(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	var req struct {
		Content string `json:"content"`
		Raw     string `json:"raw"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	snapName := uuid.New().String()
	snap := content.NewSnapshot(snapName)
	snap.Spec.Content = req.Content
	snap.Spec.RawContent = req.Raw

	if err := shared.CreateExtension(c.Request.Context(), snap); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	post.Spec.HeadSnapshot = snapName

	if err := shared.UpdateExtension(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if post.IsPublished() {
		indexPostAsync(post)
	}

	c.JSON(http.StatusOK, convertPostToHaloFormat(*post))
}

func ListPostSnapshots(c *gin.Context) {
	id := c.Param("id")

	post := content.NewPost("")
	if err := shared.GetExtension(c.Request.Context(), id, post); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": []interface{}{},
		"total": 0,
	})
}

func generatePostExcerpt(ctx context.Context, post *content.Post) string {
	if post.Spec.ReleaseSnapshot == "" {
		return ""
	}

	snap := content.NewSnapshot(post.Spec.ReleaseSnapshot)
	if err := shared.GetExtension(ctx, post.Spec.ReleaseSnapshot, snap); err != nil {
		return ""
	}

	contentStr := snap.Spec.Content
	if contentStr == "" {
		return ""
	}

	// Remove HTML tags
	text := stripHTMLTags(contentStr)

	// Trim whitespace
	text = strings.TrimSpace(text)

	// Limit to 150 characters
	if len(text) > 150 {
		text = text[:150] + "..."
	}

	return text
}

func indexPostAsync(post *content.Post) {
	if SearchEngine == nil || !SearchEngine.Available() {
		return
	}
	go func() {
		if !post.IsPublished() || post.IsRecycled() {
			docID := search.DocumentTypePost + "-" + post.Metadata.Name
			if err := SearchEngine.Delete([]string{docID}); err != nil {
				log.Error().Err(err).Str("postName", post.Metadata.Name).Msg("Failed to delete post index")
			} else {
				log.Debug().Str("postName", post.Metadata.Name).Msg("Post index deleted (not published)")
			}
			return
		}

		contentStr := ""
		snapshotName := post.Spec.ReleaseSnapshot
		if snapshotName == "" {
			snapshotName = post.Spec.HeadSnapshot
		}
		if snapshotName != "" {
			snap, err := shared.GetSnapshot(context.Background(), snapshotName)
			if err == nil {
				contentStr = snap.Spec.Content
			}
		}
		doc := search.ConvertPostToDocument(post, contentStr)
		if err := SearchEngine.AddOrUpdate([]*search.Document{doc}); err != nil {
			log.Error().Err(err).Str("postName", post.Metadata.Name).Msg("Failed to index post")
		} else {
			log.Debug().Str("postName", post.Metadata.Name).Msg("Post indexed successfully")
		}
	}()
}

func deletePostIndexAsync(postName string) {
	if SearchEngine == nil || !SearchEngine.Available() {
		return
	}
	go func() {
		docID := search.DocumentTypePost + "-" + postName
		if err := SearchEngine.Delete([]string{docID}); err != nil {
			log.Error().Err(err).Str("postName", postName).Msg("Failed to delete post index")
		} else {
			log.Debug().Str("postName", postName).Msg("Post index deleted successfully")
		}
	}()
}
