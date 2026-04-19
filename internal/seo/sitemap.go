package seo

import (
	"context"
	"fmt"
	"os"
	"strings"
	"text/template"
	"time"

	"gorm.io/gorm"

	"openolah/internal/models"
	"openolah/internal/queue"
)

const (
	TaskTypeSitemapGenerate = "sitemap_generate"
	SitemapFilePath          = "public/sitemap.xml"
	SitemapMaxURLs           = 50000
	SitemapMaxSize           = 50 * 1024 * 1024
)

type SitemapItem struct {
	Loc        string
	LastMod    time.Time
	ChangeFreq string
	Priority   float64
}

type SitemapGenerator struct {
	db       *gorm.DB
	queue    queue.Queue
	siteURL  string
	cacheTTL time.Duration
}

func NewSitemapGenerator(db *gorm.DB, q queue.Queue, siteURL string) *SitemapGenerator {
	return &SitemapGenerator{
		db:       db,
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

	xml, err := s.buildXML(items)
	if err != nil {
		return fmt.Errorf("failed to build sitemap XML: %w", err)
	}

	oldContent, _ := os.ReadFile(SitemapFilePath)

	if err := os.WriteFile(SitemapFilePath, []byte(xml), 0644); err != nil {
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

	var posts []models.Post
	if err := s.db.WithContext(ctx).Where("status = ?", "PUBLISHED").
		Order("updated_at DESC").Limit(SitemapMaxURLs).Find(&posts).Error; err != nil {
		return nil, err
	}

	for _, post := range posts {
		items = append(items, SitemapItem{
			Loc:        s.siteURL + "/post/" + post.Slug,
			LastMod:    post.UpdatedAt,
			ChangeFreq: "weekly",
			Priority:   0.8,
		})
	}

	var pages []models.Page
	if err := s.db.WithContext(ctx).Where("status = ?", "PUBLISHED").
		Order("updated_at DESC").Limit(SitemapMaxURLs).Find(&pages).Error; err != nil {
		return nil, err
	}

	for _, page := range pages {
		items = append(items, SitemapItem{
			Loc:        s.siteURL + "/page/" + page.Slug,
			LastMod:    page.UpdatedAt,
			ChangeFreq: "monthly",
			Priority:   0.6,
		})
	}

	var categories []models.Category
	if err := s.db.WithContext(ctx).Find(&categories).Error; err != nil {
		return nil, err
	}

	for _, category := range categories {
		items = append(items, SitemapItem{
			Loc:        s.siteURL + "/category/" + category.Slug,
			LastMod:    category.UpdatedAt,
			ChangeFreq: "weekly",
			Priority:   0.7,
		})
	}

	var tags []models.Tag
	if err := s.db.WithContext(ctx).Find(&tags).Error; err != nil {
		return nil, err
	}

	for _, tag := range tags {
		items = append(items, SitemapItem{
			Loc:        s.siteURL + "/tag/" + tag.Slug,
			LastMod:    tag.UpdatedAt,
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
