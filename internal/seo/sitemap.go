package seo

import (
	"context"
	"fmt"
	"os"
	"strings"
	"text/template"
	"time"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
	"openolah/internal/queue"
)

const (
	TaskTypeSitemapGenerate = "sitemap_generate"
	SitemapFilePath         = "public/sitemap.xml"
	SitemapMaxURLs          = 50000
	SitemapMaxSize          = 50 * 1024 * 1024
)

type SitemapItem struct {
	Loc        string
	LastMod    time.Time
	ChangeFreq string
	Priority   float64
}

type SitemapGenerator struct {
	client   resource.ExtensionClient
	queue    queue.Queue
	siteURL  string
	cacheTTL time.Duration
}

func NewSitemapGenerator(client resource.ExtensionClient, q queue.Queue, siteURL string) *SitemapGenerator {
	return &SitemapGenerator{
		client:   client,
		queue:    q,
		siteURL:  siteURL,
		cacheTTL: 24 * time.Hour,
	}
}

func (s *SitemapGenerator) EnqueueGenerate(ctx context.Context) error {
	task := queue.NewTask("", TaskTypeSitemapGenerate, map[string]interface{}{
		"site_url": s.siteURL,
	}, 3)
	return s.queue.Enqueue(ctx, task)
}

func (s *SitemapGenerator) GenerateSync() error {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	items, err := s.collectItems(ctx)
	if err != nil {
		return fmt.Errorf("failed to collect sitemap items: %w", err)
	}

	xmlData, err := s.buildXML(items)
	if err != nil {
		return fmt.Errorf("failed to build sitemap XML: %w", err)
	}

	oldContent, _ := os.ReadFile(SitemapFilePath)

	if err := os.WriteFile(SitemapFilePath, []byte(xmlData), 0644); err != nil {
		if len(oldContent) > 0 {
			os.WriteFile(SitemapFilePath, oldContent, 0644)
		}
		return fmt.Errorf("failed to write sitemap file: %w", err)
	}

	return nil
}

func (s *SitemapGenerator) collectItems(ctx context.Context) ([]SitemapItem, error) {
	var items []SitemapItem

	items = append(items, SitemapItem{
		Loc:        s.siteURL,
		LastMod:    time.Now(),
		ChangeFreq: "daily",
		Priority:   1.0,
	})

	postGVK := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	postOpts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "metadata.creationTimestamp",
		SortDesc: true,
		Page:     1,
		PageSize: SitemapMaxURLs,
	}

	posts, err := s.client.List(ctx, postGVK, postOpts)
	if err != nil {
		return nil, err
	}

	for _, ext := range posts {
		post, ok := ext.(*content.Post)
		if !ok {
			continue
		}

		lastMod := time.Now()
		if post.Status.LastModifyTime != nil {
			lastMod = *post.Status.LastModifyTime
		} else {
			lastMod = post.Metadata.CreationTimestamp
		}

		items = append(items, SitemapItem{
			Loc:        s.siteURL + "/post/" + post.Spec.Slug,
			LastMod:    lastMod,
			ChangeFreq: "weekly",
			Priority:   0.8,
		})
	}

	pageGVK := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}

	pageOpts := resource.ListOptions{
		Labels: map[string]string{
			content.PostLabelPublished: "true",
		},
		SortBy:   "metadata.creationTimestamp",
		SortDesc: true,
		Page:     1,
		PageSize: SitemapMaxURLs,
	}

	pages, err := s.client.List(ctx, pageGVK, pageOpts)
	if err != nil {
		return nil, err
	}

	for _, ext := range pages {
		page, ok := ext.(*content.SinglePage)
		if !ok {
			continue
		}

		lastMod := time.Now()
		if page.Status.LastModifyTime != nil {
			lastMod = *page.Status.LastModifyTime
		} else {
			lastMod = page.Metadata.CreationTimestamp
		}

		items = append(items, SitemapItem{
			Loc:        s.siteURL + "/page/" + page.Spec.Slug,
			LastMod:    lastMod,
			ChangeFreq: "monthly",
			Priority:   0.6,
		})
	}

	categoryGVK := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}

	categoryOpts := resource.ListOptions{
		Page:     1,
		PageSize: SitemapMaxURLs,
	}

	categories, err := s.client.List(ctx, categoryGVK, categoryOpts)
	if err != nil {
		return nil, err
	}

	for _, ext := range categories {
		category, ok := ext.(*content.Category)
		if !ok {
			continue
		}

		lastMod := category.Metadata.CreationTimestamp

		items = append(items, SitemapItem{
			Loc:        s.siteURL + "/category/" + category.Spec.Slug,
			LastMod:    lastMod,
			ChangeFreq: "weekly",
			Priority:   0.7,
		})
	}

	tagGVK := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}

	tagOpts := resource.ListOptions{
		Page:     1,
		PageSize: SitemapMaxURLs,
	}

	tags, err := s.client.List(ctx, tagGVK, tagOpts)
	if err != nil {
		return nil, err
	}

	for _, ext := range tags {
		tag, ok := ext.(*content.Tag)
		if !ok {
			continue
		}

		lastMod := tag.Metadata.CreationTimestamp

		items = append(items, SitemapItem{
			Loc:        s.siteURL + "/tag/" + tag.Spec.Slug,
			LastMod:    lastMod,
			ChangeFreq: "weekly",
			Priority:   0.5,
		})
	}

	if len(items) > SitemapMaxURLs {
		items = items[:SitemapMaxURLs]
	}

	return items, nil
}

func (s *SitemapGenerator) buildXML(items []SitemapItem) (string, error) {
	const sitemapTpl = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
{{range .Items}}
<url>
<loc>{{.Loc}}</loc>
<lastmod>{{.LastMod.Format "2006-01-02T15:04:05Z07:00"}}</lastmod>
<changefreq>{{.ChangeFreq}}</changefreq>
<priority>{{.Priority}}</priority>
</url>
{{end}}
</urlset>`

	tmpl, err := template.New("sitemap").Parse(sitemapTpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, map[string]interface{}{"Items": items}); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func (s *SitemapGenerator) GetSitemap() ([]byte, error) {
	data, err := os.ReadFile(SitemapFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := s.GenerateSync(); err != nil {
				return nil, err
			}
			return os.ReadFile(SitemapFilePath)
		}
		return nil, err
	}
	return data, nil
}
