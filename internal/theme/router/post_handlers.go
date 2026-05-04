package router

import (
	"context"
	"net/http"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"

	"github.com/gin-gonic/gin"
)

func (tr *ThemeRouter) handlePost(c *gin.Context) {
	slug := c.Param("slug")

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
	}

	extensions, err := tr.client.List(context.Background(), postGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Post not found")
		return
	}

	var post *content.Post
	for _, ext := range extensions {
		if p, ok := ext.(*content.Post); ok && p.Spec.Slug == slug {
			post = p
			break
		}
	}

	if post == nil {
		c.String(http.StatusNotFound, "Post not found")
		return
	}

	tr.incrementPostVisit(post.Metadata.Name)

	if post.Spec.HeadSnapshot != "" {
		snapshot := content.NewSnapshot(post.Spec.HeadSnapshot)
		if err := tr.client.Get(context.Background(), post.Spec.HeadSnapshot, snapshot); err == nil {
			post.SetContent(snapshot.Spec.Content)
		}
	} else if post.Spec.ReleaseSnapshot != "" {
		snapshot := content.NewSnapshot(post.Spec.ReleaseSnapshot)
		if err := tr.client.Get(context.Background(), post.Spec.ReleaseSnapshot, snapshot); err == nil {
			post.SetContent(snapshot.Spec.Content)
		}
	}

	site := tr.loadSiteData(c.Request.Context())

	contentText := post.Content()
	wordCount, readTime := calculateWordCountAndReadTime(contentText)

	stats := tr.getPostStats(post.Metadata.Name)

	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site:      site,
		Post:      post,
		WordCount: wordCount,
		ReadTime:  readTime,
		Stats:     stats,
		Tags:      tags,
	}

	tr.renderTemplate(c, "post.html", data)
}

func (tr *ThemeRouter) handlePage(c *gin.Context) {
	slug := c.Param("slug")

	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	pageGVK := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}

	opts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
	}

	extensions, err := tr.client.List(context.Background(), pageGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	var page *content.SinglePage
	for _, ext := range extensions {
		if p, ok := ext.(*content.SinglePage); ok && p.Spec.Slug == slug {
			page = p
			break
		}
	}

	if page == nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	if page.Spec.HeadSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.HeadSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.HeadSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	} else if page.Spec.ReleaseSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.ReleaseSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.ReleaseSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	}

	site := tr.loadSiteData(c.Request.Context())

	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site: site,
		Page: page,
		Tags: tags,
	}

	tr.renderTemplate(c, "page.html", data)
}

func (tr *ThemeRouter) handleAboutPage(c *gin.Context) {
	tr.handlePageBySlug(c, "about")
}

func (tr *ThemeRouter) handlePageBySlug(c *gin.Context, slug string) {
	theme := tr.themeManager.GetActiveTheme()
	if theme == nil {
		c.String(http.StatusNotFound, "No active theme")
		return
	}

	pageGVK := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}

	opts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
	}

	extensions, err := tr.client.List(context.Background(), pageGVK, opts)
	if err != nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	var page *content.SinglePage
	for _, ext := range extensions {
		if p, ok := ext.(*content.SinglePage); ok && p.Spec.Slug == slug {
			page = p
			break
		}
	}

	if page == nil {
		c.String(http.StatusNotFound, "Page not found")
		return
	}

	if page.Spec.HeadSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.HeadSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.HeadSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	} else if page.Spec.ReleaseSnapshot != "" {
		snapshot := content.NewSnapshot(page.Spec.ReleaseSnapshot)
		if err := tr.client.Get(context.Background(), page.Spec.ReleaseSnapshot, snapshot); err == nil {
			page.SetContent(snapshot.Spec.Content)
		}
	}

	site := tr.loadSiteData(c.Request.Context())

	tags := tr.loadAllTags(c.Request.Context())

	data := PageData{
		Site: site,
		Page: page,
		Tags: tags,
	}

	tr.renderTemplate(c, "page.html", data)
}
