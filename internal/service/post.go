package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/search"
)

type PostService interface {
	CreatePost(ctx context.Context, post *content.Post) error
	GetPost(ctx context.Context, name string) (*content.Post, error)
	GetPostWithSnapshot(ctx context.Context, name string) (*content.Post, error)
	ListPosts(ctx context.Context, opts resource.ListOptions) ([]content.Post, int64, error)
	UpdatePost(ctx context.Context, post *content.Post) error
	DeletePost(ctx context.Context, name string) error
	PublishPost(ctx context.Context, name string) (*content.Post, error)
	UnpublishPost(ctx context.Context, name string) (*content.Post, error)
	RecyclePost(ctx context.Context, name string) (*content.Post, error)
	CheckSlugExists(ctx context.Context, slug string, excludeName string) (bool, error)
	GetHeadContent(ctx context.Context, name string) (*ContentResult, error)
	GetReleaseContent(ctx context.Context, name string) (*ContentResult, error)
	UpdateContent(ctx context.Context, name string, raw, contentStr, rawType, owner string) (*content.Post, error)
	ListSnapshots(ctx context.Context, postName string, opts resource.ListOptions) ([]SnapshotInfo, error)
	ConvertToListedPost(ctx context.Context, post content.Post) (map[string]interface{}, error)
	ConvertToHaloFormat(post content.Post) map[string]interface{}
}

type ContentResult struct {
	SnapshotName string
	Raw          string
	Content      string
	RawType      string
}

type SnapshotInfo struct {
	Name              string
	CreationTimestamp time.Time
	Labels            map[string]string
	Annotations       map[string]string
	SubjectRef        content.Ref
	RawType           string
	Owner             string
}

type postService struct {
	client       resource.ExtensionClient
	snapService  SnapshotService
	catService   CategoryService
	tagService   TagService
	userService  UserService
	searchEngine search.SearchEngine
}

func NewPostService(client resource.ExtensionClient, searchEngine search.SearchEngine) PostService {
	return &postService{
		client:       client,
		snapService:  NewSnapshotService(client),
		catService:   NewCategoryService(client),
		tagService:   NewTagService(client),
		userService:  NewUserService(client),
		searchEngine: searchEngine,
	}
}

func (s *postService) CreatePost(ctx context.Context, post *content.Post) error {
	return s.client.Create(ctx, post)
}

func (s *postService) GetPost(ctx context.Context, name string) (*content.Post, error) {
	post := content.NewPost(name)
	err := s.client.Get(ctx, name, post)
	if err != nil {
		return nil, err
	}
	return post, nil
}

func (s *postService) GetPostWithSnapshot(ctx context.Context, name string) (*content.Post, error) {
	post, err := s.GetPost(ctx, name)
	if err != nil {
		return nil, err
	}

	labels := post.Metadata.GetLabels()
	if _, exists := labels[content.PostLabelDeleted]; !exists {
		if post.Spec.Deleted {
			labels[content.PostLabelDeleted] = "true"
		} else {
			labels[content.PostLabelDeleted] = "false"
		}
		if err := s.client.Update(ctx, post); err != nil {
			return nil, fmt.Errorf("failed to update post labels: %w", err)
		}
	}

	if post.Spec.HeadSnapshot == "" {
		snapshotName := uuid.New().String()
		snapshot := content.NewSnapshot(snapshotName)
		snapshot.Spec.SubjectRef = content.Ref{
			Group:   content.PostGroup,
			Version: content.PostVersion,
			Kind:    content.PostKind,
			Name:    name,
		}
		snapshot.Spec.RawType = "HTML"

		if err := s.client.Create(ctx, snapshot); err != nil {
			return nil, fmt.Errorf("failed to create empty snapshot: %w", err)
		}

		post.Spec.HeadSnapshot = snapshotName
		post.Spec.BaseSnapshot = snapshotName
		if err := s.client.Update(ctx, post); err != nil {
			return nil, fmt.Errorf("failed to update post with snapshot: %w", err)
		}
	}

	return post, nil
}

func (s *postService) ListPosts(ctx context.Context, opts resource.ListOptions) ([]content.Post, int64, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	total, err := s.client.Count(ctx, gvk, opts)
	if err != nil {
		return nil, 0, err
	}

	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, 0, err
	}
	posts := make([]content.Post, 0, len(exts))
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			posts = append(posts, *post)
		}
	}
	return posts, total, nil
}

func (s *postService) UpdatePost(ctx context.Context, post *content.Post) error {
	if err := s.client.Update(ctx, post); err != nil {
		return err
	}
	s.indexPostAsync(post)
	return nil
}

func (s *postService) DeletePost(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}
	err := s.client.Delete(ctx, name, gvk)
	if err != nil {
		return err
	}
	s.deletePostIndexAsync(name)
	return nil
}

func (s *postService) PublishPost(ctx context.Context, name string) (*content.Post, error) {
	post, err := s.GetPostWithSnapshot(ctx, name)
	if err != nil {
		return nil, err
	}

	post.Spec.Publish = true
	now := time.Now()
	post.Spec.PublishTime = &now
	post.SetPublished(true)

	// Set permalink
	if post.Status.Permalink == "" {
		post.Status.Permalink = fmt.Sprintf("/post/%s", post.Spec.Slug)
	}

	// Set excerpt if auto-generate is enabled
	if post.Spec.Excerpt.AutoGenerate && post.Status.Excerpt == "" {
		excerpt := s.generateExcerpt(ctx, post)
		if excerpt != "" {
			post.Status.Excerpt = excerpt
		}
	}

	// Set phase
	post.Status.Phase = string(content.PostPhasePublished)

	if err := s.client.Update(ctx, post); err != nil {
		return nil, err
	}
	s.indexPostAsync(post)
	return post, nil
}

func (s *postService) UnpublishPost(ctx context.Context, name string) (*content.Post, error) {
	post, err := s.GetPostWithSnapshot(ctx, name)
	if err != nil {
		return nil, err
	}

	post.Spec.Publish = false
	post.SetPublished(false)

	if err := s.client.Update(ctx, post); err != nil {
		return nil, err
	}
	s.indexPostAsync(post)
	return post, nil
}

func (s *postService) RecyclePost(ctx context.Context, name string) (*content.Post, error) {
	post, err := s.GetPostWithSnapshot(ctx, name)
	if err != nil {
		return nil, err
	}

	post.Spec.Deleted = true
	post.SetRecycled(true)

	if err := s.client.Update(ctx, post); err != nil {
		return nil, err
	}
	s.indexPostAsync(post)
	return post, nil
}

func (s *postService) CheckSlugExists(ctx context.Context, slug string, excludeName string) (bool, error) {
	opts := resource.ListOptions{
		Page:     1,
		PageSize: 1000,
	}

	posts, _, err := s.ListPosts(ctx, opts)
	if err != nil {
		return false, err
	}

	for _, post := range posts {
		if post.Metadata.Name != excludeName && post.Spec.Slug == slug {
			return true, nil
		}
	}
	return false, nil
}

func (s *postService) GetHeadContent(ctx context.Context, name string) (*ContentResult, error) {
	post, err := s.GetPostWithSnapshot(ctx, name)
	if err != nil {
		return nil, err
	}

	if post.Spec.HeadSnapshot == "" {
		return &ContentResult{RawType: "HTML"}, nil
	}

	snap, err := s.snapService.GetSnapshot(ctx, post.Spec.HeadSnapshot)
	if err != nil {
		return &ContentResult{SnapshotName: post.Spec.HeadSnapshot, RawType: "HTML"}, nil
	}

	raw := snap.Spec.RawContent
	if raw == "" {
		raw = snap.Spec.Content
	}

	return &ContentResult{
		SnapshotName: post.Spec.HeadSnapshot,
		Raw:          raw,
		Content:      snap.Spec.Content,
		RawType:      snap.Spec.RawType,
	}, nil
}

func (s *postService) GetReleaseContent(ctx context.Context, name string) (*ContentResult, error) {
	post, err := s.GetPostWithSnapshot(ctx, name)
	if err != nil {
		return nil, err
	}

	if post.Spec.ReleaseSnapshot == "" {
		return &ContentResult{RawType: "HTML"}, nil
	}

	snap, err := s.snapService.GetSnapshot(ctx, post.Spec.ReleaseSnapshot)
	if err != nil {
		return &ContentResult{RawType: "HTML"}, nil
	}

	return &ContentResult{
		SnapshotName: snap.Metadata.Name,
		Raw:          snap.Spec.RawContent,
		Content:      snap.Spec.Content,
		RawType:      snap.Spec.RawType,
	}, nil
}

func (s *postService) UpdateContent(ctx context.Context, name string, raw, contentStr, rawType, owner string) (*content.Post, error) {
	post, err := s.GetPostWithSnapshot(ctx, name)
	if err != nil {
		return nil, err
	}

	snapName := uuid.New().String()
	snap := content.NewSnapshot(snapName)
	now := time.Now()
	snap.Spec = content.SnapshotSpec{
		SubjectRef: content.Ref{
			Group:   content.PostGroup,
			Version: content.PostVersion,
			Kind:    content.PostKind,
			Name:    name,
		},
		RawContent:     raw,
		Content:        contentStr,
		RawType:        rawType,
		Owner:          owner,
		LastModifyTime: &now,
	}

	if err := s.client.Create(ctx, snap); err != nil {
		return nil, fmt.Errorf("failed to create snapshot")
	}

	post.Spec.HeadSnapshot = snapName

	if err := s.client.Update(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s *postService) ListSnapshots(ctx context.Context, postName string, opts resource.ListOptions) ([]SnapshotInfo, error) {
	snaps, err := s.snapService.ListSnapshots(ctx, opts)
	if err != nil {
		return nil, err
	}

	items := make([]SnapshotInfo, 0)
	for _, snap := range snaps {
		if snap.Spec.SubjectRef.Name != postName {
			continue
		}
		items = append(items, SnapshotInfo{
			Name:              snap.Metadata.Name,
			CreationTimestamp: snap.Metadata.CreationTimestamp,
			Labels:            snap.Metadata.Labels,
			Annotations:       snap.Metadata.Annotations,
			SubjectRef:        snap.Spec.SubjectRef,
			RawType:           snap.Spec.RawType,
			Owner:             snap.Spec.Owner,
		})
	}
	return items, nil
}

func (s *postService) ConvertToListedPost(ctx context.Context, post content.Post) (map[string]interface{}, error) {
	postMap := s.ConvertToHaloFormat(post)

	categories := make([]map[string]interface{}, 0)
	for _, catName := range post.Spec.Categories {
		cat, err := s.catService.GetCategory(ctx, catName)
		if err != nil {
			continue
		}
		categories = append(categories, map[string]interface{}{
			"apiVersion": content.CategoryGroup + "/" + content.CategoryVersion,
			"kind":       content.CategoryKind,
			"metadata": map[string]interface{}{
				"name":              cat.Metadata.Name,
				"creationTimestamp": cat.Metadata.CreationTimestamp,
			},
			"spec": map[string]interface{}{
				"displayName":  cat.Spec.DisplayName,
				"slug":         cat.Spec.Slug,
				"description":  cat.Spec.Description,
				"cover":        cat.Spec.Cover,
				"template":     cat.Spec.Template,
				"priority":     cat.Spec.Priority,
				"parentName":   cat.Spec.ParentName,
				"hideFromList": cat.Spec.HideFromList,
				"children":     cat.Spec.Children,
			},
			"status": map[string]interface{}{
				"permalink": cat.Status.Permalink,
			},
		})
	}

	tags := make([]map[string]interface{}, 0)
	for _, tagName := range post.Spec.Tags {
		tag, err := s.tagService.GetTag(ctx, tagName)
		if err != nil {
			continue
		}
		tags = append(tags, map[string]interface{}{
			"apiVersion": content.TagGroup + "/" + content.TagVersion,
			"kind":       content.TagKind,
			"metadata": map[string]interface{}{
				"name":              tag.Metadata.Name,
				"creationTimestamp": tag.Metadata.CreationTimestamp,
			},
			"spec": map[string]interface{}{
				"displayName": tag.Spec.DisplayName,
				"slug":        tag.Spec.Slug,
				"color":       tag.Spec.Color,
				"cover":       tag.Spec.Cover,
			},
			"status": map[string]interface{}{
				"permalink": tag.Status.Permalink,
			},
		})
	}

	ownerName := post.GetOwner()
	owner := map[string]interface{}{
		"name":        ownerName,
		"displayName": ownerName,
		"avatar":      "",
	}
	contributors := []map[string]interface{}{owner}

	if ownerName != "" {
		user, err := s.userService.GetUser(ctx, ownerName)
		if err == nil {
			displayName := user.Spec.DisplayName
			if displayName == "" {
				displayName = ownerName
			}
			owner = map[string]interface{}{
				"name":        user.Metadata.Name,
				"displayName": displayName,
				"avatar":      user.Spec.Avatar,
			}
			contributors = []map[string]interface{}{owner}
		}
	}

	result := map[string]interface{}{
		"post":         postMap,
		"categories":   categories,
		"tags":         tags,
		"contributors": contributors,
		"owner":        owner,
		"stats": map[string]interface{}{
			"upvote":          0,
			"downvote":        0,
			"visit":           0,
			"comment":         0,
			"approvedComment": 0,
		},
	}

	return result, nil
}

func (s *postService) ConvertToHaloFormat(post content.Post) map[string]interface{} {
	status := "DRAFT"
	if post.Spec.Publish {
		status = "PUBLISHED"
	}

	return map[string]interface{}{
		"apiVersion": content.PostGroup + "/" + content.PostVersion,
		"kind":       content.PostKind,
		"metadata": map[string]interface{}{
			"name":              post.Metadata.Name,
			"creationTimestamp": post.Metadata.CreationTimestamp,
			"labels":            post.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"title":           post.Spec.Title,
			"slug":            post.Spec.Slug,
			"publish":         post.Spec.Publish,
			"publishTime":     post.Spec.PublishTime,
			"headSnapshot":    post.Spec.HeadSnapshot,
			"baseSnapshot":    post.Spec.BaseSnapshot,
			"releaseSnapshot": post.Spec.ReleaseSnapshot,
			"categories":      post.Spec.Categories,
			"tags":            post.Spec.Tags,
			"allowComment":    post.Spec.AllowComment,
			"excerpt":         post.Spec.Excerpt,
			"cover":           post.Spec.Cover,
			"deleted":         post.Spec.Deleted,
			"visible":         post.Spec.Visible,
		},
		"status": map[string]interface{}{
			"phase":     status,
			"permalink": post.Status.Permalink,
		},
	}
}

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

func (s *postService) indexPostAsync(post *content.Post) {
	if s.searchEngine == nil || !s.searchEngine.Available() {
		return
	}
	go func() {
		if !post.IsPublished() || post.IsRecycled() {
			docID := search.DocumentTypePost + "-" + post.Metadata.Name
			if err := s.searchEngine.Delete([]string{docID}); err != nil {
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
			snap, err := s.snapService.GetSnapshot(context.Background(), snapshotName)
			if err == nil {
				contentStr = snap.Spec.Content
			}
		}
		if len(contentStr) < 50 && post.Spec.HeadSnapshot != "" && post.Spec.HeadSnapshot != snapshotName {
			snap, err := s.snapService.GetSnapshot(context.Background(), post.Spec.HeadSnapshot)
			if err == nil && len(snap.Spec.Content) > len(contentStr) {
				contentStr = snap.Spec.Content
			}
		}
		doc := search.ConvertPostToDocument(post, contentStr)
		if err := s.searchEngine.AddOrUpdate([]*search.Document{doc}); err != nil {
			log.Error().Err(err).Str("postName", post.Metadata.Name).Msg("Failed to index post")
		} else {
			log.Debug().Str("postName", post.Metadata.Name).Msg("Post indexed successfully")
		}
	}()
}

func (s *postService) deletePostIndexAsync(postName string) {
	if s.searchEngine == nil || !s.searchEngine.Available() {
		return
	}
	go func() {
		docID := search.DocumentTypePost + "-" + postName
		if err := s.searchEngine.Delete([]string{docID}); err != nil {
			log.Error().Err(err).Str("postName", postName).Msg("Failed to delete post index")
		} else {
			log.Debug().Str("postName", postName).Msg("Post index deleted successfully")
		}
	}()
}

func (s *postService) generateExcerpt(ctx context.Context, post *content.Post) string {
	if post.Spec.ReleaseSnapshot == "" {
		return ""
	}

	snap, err := s.snapService.GetSnapshot(ctx, post.Spec.ReleaseSnapshot)
	if err != nil {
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

func stripHTMLTags(html string) string {
	var result strings.Builder
	inTag := false

	for _, r := range html {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}

	return result.String()
}
