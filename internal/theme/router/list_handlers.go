package router

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"

	"github.com/gin-gonic/gin"
)

func (tr *ThemeRouter) handleCategory(c *gin.Context) {
	slug := c.Param("slug")

	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	categoryGVK := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}

	opts := resource.ListOptions{}
	extensions, err := tr.client.List(context.Background(), categoryGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Category not found")
		return
	}

	var category *content.Category
	for _, ext := range extensions {
		if cat, ok := ext.(*content.Category); ok && cat.Spec.Slug == slug {
			category = cat
			break
		}
	}

	if category == nil {
		c.String(http.StatusNotFound, "Category not found")
		return
	}

	page := c.DefaultQuery("page", "1")
	pageSize := 10

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	postOpts := resource.ListOptions{
		Page:     parseInt(page, 1),
		PageSize: pageSize,
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "creationTimestamp",
		SortDesc: true,
	}

	postExtensions, err := tr.client.List(context.Background(), postGVK, postOpts)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	posts := make([]*content.Post, 0)
	for _, ext := range postExtensions {
		if post, ok := ext.(*content.Post); ok {
			for _, catName := range post.Spec.Categories {
				if catName == category.Metadata.Name {
					posts = append(posts, post)
					break
				}
			}
		}
	}

	site := tr.loadSiteData(c.Request.Context())

	tagNameMap := tr.loadTagNameMap(c.Request.Context())
	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site:        site,
		Posts:       posts,
		Category:    category,
		TotalPosts:  len(posts),
		Pagination:  &PaginationData{},
		CurrentYear: time.Now().Year(),
		TagNameMap:  tagNameMap,
		Tags:        tags,
	}

	tr.renderTemplate(c, "category.html", data)
}

func (tr *ThemeRouter) handleTag(c *gin.Context) {
	slug := c.Param("slug")

	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	tagGVK := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}

	opts := resource.ListOptions{}
	extensions, err := tr.client.List(context.Background(), tagGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Tag not found")
		return
	}

	var tag *content.Tag
	for _, ext := range extensions {
		if t, ok := ext.(*content.Tag); ok && t.Spec.Slug == slug {
			tag = t
			break
		}
	}

	if tag == nil {
		c.String(http.StatusNotFound, "Tag not found")
		return
	}

	page := c.DefaultQuery("page", "1")
	pageSize := 10

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	postOpts := resource.ListOptions{
		Page:     parseInt(page, 1),
		PageSize: pageSize,
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "creationTimestamp",
		SortDesc: true,
	}

	postExtensions, err := tr.client.List(context.Background(), postGVK, postOpts)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	posts := make([]*content.Post, 0)
	for _, ext := range postExtensions {
		if post, ok := ext.(*content.Post); ok {
			for _, tagName := range post.Spec.Tags {
				if tagName == tag.Metadata.Name {
					posts = append(posts, post)
					break
				}
			}
		}
	}

	fmt.Printf("[DEBUG] handleTag: tag=%s, posts count=%d, TotalPosts=%d\n", tag.Spec.Slug, len(posts), len(posts))

	site := tr.loadSiteData(c.Request.Context())

	tagNameMap := tr.loadTagNameMap(c.Request.Context())
	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site:        site,
		Posts:       posts,
		Tag:         tag,
		TotalPosts:  len(posts),
		Pagination:  &PaginationData{},
		CurrentYear: time.Now().Year(),
		TagNameMap:  tagNameMap,
		Tags:        tags,
	}

	fmt.Printf("[DEBUG] handleTag: data.TotalPosts=%d, len(data.Posts)=%d\n", data.TotalPosts, len(data.Posts))

	tr.renderTemplate(c, "tag.html", data)
}

func (tr *ThemeRouter) handleArchives(c *gin.Context) {
	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	opts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "creationTimestamp",
		SortDesc: true,
	}

	extensions, err := tr.client.List(context.Background(), postGVK, opts)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	posts := make([]*content.Post, 0, len(extensions))
	for _, ext := range extensions {
		if post, ok := ext.(*content.Post); ok {
			posts = append(posts, post)
		}
	}

	archivePosts := make(map[int][]*content.Post)
	for _, post := range posts {
		var year int
		if post.Spec.PublishTime != nil {
			year = post.Spec.PublishTime.Year()
		} else {
			year = post.Metadata.CreationTimestamp.Year()
		}
		archivePosts[year] = append(archivePosts[year], post)
	}

	years := make([]int, 0, len(archivePosts))
	for year := range archivePosts {
		years = append(years, year)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))

	site := tr.loadSiteData(c.Request.Context())

	tagNameMap := tr.loadTagNameMap(c.Request.Context())
	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site:         site,
		ArchivePosts: archivePosts,
		ArchiveYears: years,
		TagNameMap:   tagNameMap,
		Tags:         tags,
	}

	tr.renderTemplate(c, "archives.html", data)
}
