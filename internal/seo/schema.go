package seo

import (
	"context"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"

	"openolah/internal/models"
)

type SchemaType string

const (
	SchemaTypeWebSite        SchemaType = "WebSite"
	SchemaTypeArticle        SchemaType = "Article"
	SchemaTypeBlogPosting    SchemaType = "BlogPosting"
	SchemaTypeOrganization   SchemaType = "Organization"
	SchemaTypePerson         SchemaType = "Person"
	SchemaTypeBreadcrumbList SchemaType = "BreadcrumbList"
)

type WebSiteSchema struct {
	Context string `json:"@context"`
	Type    string `json:"@type"`
	Name    string `json:"name"`
	URL     string `json:"url"`
}

type OrganizationSchema struct {
	Context      string        `json:"@context"`
	Type         string        `json:"@type"`
	Name         string        `json:"name"`
	URL          string        `json:"url"`
	Logo         string        `json:"logo,omitempty"`
	Description  string        `json:"description,omitempty"`
	SameAs       []string      `json:"sameAs,omitempty"`
	ContactPoint *ContactPoint `json:"contactPoint,omitempty"`
}

type ContactPoint struct {
	Type        string `json:"@type"`
	Telephone   string `json:"telephone,omitempty"`
	ContactType string `json:"contactType,omitempty"`
	Email       string `json:"email,omitempty"`
}

type PersonSchema struct {
	Context  string   `json:"@context"`
	Type     string   `json:"@type"`
	Name     string   `json:"name"`
	URL      string   `json:"url,omitempty"`
	Image    string   `json:"image,omitempty"`
	JobTitle string   `json:"jobTitle,omitempty"`
	Email    string   `json:"email,omitempty"`
	SameAs   []string `json:"sameAs,omitempty"`
}

type ArticleSchema struct {
	Context          string     `json:"@context"`
	Type             string     `json:"@type"`
	Headline         string     `json:"headline"`
	Description      string     `json:"description,omitempty"`
	Image            string     `json:"image,omitempty"`
	DatePublished    string     `json:"datePublished"`
	DateModified     string     `json:"dateModified,omitempty"`
	Author           *Author    `json:"author,omitempty"`
	Publisher        *Publisher `json:"publisher"`
	MainEntityOfPage string     `json:"mainEntityOfPage,omitempty"`
	Url              string     `json:"url"`
}

type Author struct {
	Type string `json:"@type"`
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

type Publisher struct {
	Type string `json:"@type"`
	Name string `json:"name"`
	Logo *Logo  `json:"logo,omitempty"`
}

type Logo struct {
	Type string `json:"@type"`
	URL  string `json:"url"`
}

type BreadcrumbItem struct {
	Type string `json:"@type"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type BreadcrumbSchema struct {
	Context         string           `json:"@context"`
	Type            string           `json:"@type"`
	ItemListElement []BreadcrumbItem `json:"itemListElement"`
}

type SchemaGenerator struct {
	db       *gorm.DB
	siteURL  string
	siteName string
}

func NewSchemaGenerator(db *gorm.DB, siteURL, siteName string) *SchemaGenerator {
	return &SchemaGenerator{
		db:       db,
		siteURL:  siteURL,
		siteName: siteName,
	}
}

func (s *SchemaGenerator) GenerateWebSiteSchema(ctx context.Context) (string, error) {
	schema := WebSiteSchema{
		Context: "https://schema.org",
		Type:    string(SchemaTypeWebSite),
		Name:    s.siteName,
		URL:     s.siteURL,
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("failed to marshal website schema: %w", err)
	}

	return string(data), nil
}

func (s *SchemaGenerator) GenerateOrganizationSchema(ctx context.Context, logo, description string, sameAs []string) (string, error) {
	schema := OrganizationSchema{
		Context:     "https://schema.org",
		Type:        string(SchemaTypeOrganization),
		Name:        s.siteName,
		URL:         s.siteURL,
		Logo:        logo,
		Description: description,
		SameAs:      sameAs,
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("failed to marshal organization schema: %w", err)
	}

	return string(data), nil
}

func (s *SchemaGenerator) GeneratePersonSchema(ctx context.Context, name, url, image, jobTitle, email string, sameAs []string) (string, error) {
	schema := PersonSchema{
		Context:  "https://schema.org",
		Type:     string(SchemaTypePerson),
		Name:     name,
		URL:      url,
		Image:    image,
		JobTitle: jobTitle,
		Email:    email,
		SameAs:   sameAs,
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("failed to marshal person schema: %w", err)
	}

	return string(data), nil
}

func (s *SchemaGenerator) GenerateArticleSchema(ctx context.Context, post *models.Post) (string, error) {
	authorName := "Anonymous"
	if post.UserID > 0 {
		var user models.User
		if err := s.db.WithContext(ctx).First(&user, post.UserID).Error; err == nil {
			authorName = user.Nickname
			if authorName == "" {
				authorName = user.Username
			}
		}
	}

	publishedTime := post.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	modifiedTime := post.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")

	description := post.Summary
	if description == "" && len(post.Content) > 200 {
		description = post.Content[:200]
	}

	image := post.Thumbnail
	if image == "" {
		image = s.siteURL + "/default-og-image.png"
	}

	schema := ArticleSchema{
		Context:       "https://schema.org",
		Type:          string(SchemaTypeBlogPosting),
		Headline:      post.Title,
		Description:   description,
		Image:         image,
		DatePublished: publishedTime,
		DateModified:  modifiedTime,
		Author: &Author{
			Type: "Person",
			Name: authorName,
		},
		Publisher: &Publisher{
			Type: "Organization",
			Name: s.siteName,
		},
		MainEntityOfPage: s.siteURL + "/post/" + post.Slug,
		Url:              s.siteURL + "/post/" + post.Slug,
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("failed to marshal article schema: %w", err)
	}

	return string(data), nil
}

func (s *SchemaGenerator) GenerateBreadcrumbSchema(ctx context.Context, items []BreadcrumbItem) (string, error) {
	schema := BreadcrumbSchema{
		Context:         "https://schema.org",
		Type:            string(SchemaTypeBreadcrumbList),
		ItemListElement: items,
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("failed to marshal breadcrumb schema: %w", err)
	}

	return string(data), nil
}

func (s *SchemaGenerator) GenerateBreadcrumbHome(ctx context.Context) (string, error) {
	items := []BreadcrumbItem{
		{
			Type: "ListItem",
			Name: "Home",
			URL:  s.siteURL,
		},
	}

	return s.GenerateBreadcrumbSchema(ctx, items)
}

func (s *SchemaGenerator) GenerateBreadcrumbPost(ctx context.Context, post *models.Post) (string, error) {
	items := []BreadcrumbItem{
		{
			Type: "ListItem",
			Name: "Home",
			URL:  s.siteURL,
		},
		{
			Type: "ListItem",
			Name: "Blog",
			URL:  s.siteURL + "/posts",
		},
		{
			Type: "ListItem",
			Name: post.Title,
			URL:  s.siteURL + "/post/" + post.Slug,
		},
	}

	return s.GenerateBreadcrumbSchema(ctx, items)
}

func (s *SchemaGenerator) GenerateBreadcrumbCategory(ctx context.Context, category *models.Category) (string, error) {
	items := []BreadcrumbItem{
		{
			Type: "ListItem",
			Name: "Home",
			URL:  s.siteURL,
		},
		{
			Type: "ListItem",
			Name: "Categories",
			URL:  s.siteURL + "/categories",
		},
		{
			Type: "ListItem",
			Name: category.Name,
			URL:  s.siteURL + "/category/" + category.Slug,
		},
	}

	return s.GenerateBreadcrumbSchema(ctx, items)
}

func (s *SchemaGenerator) GenerateBreadcrumbTag(ctx context.Context, tag *models.Tag) (string, error) {
	items := []BreadcrumbItem{
		{
			Type: "ListItem",
			Name: "Home",
			URL:  s.siteURL,
		},
		{
			Type: "ListItem",
			Name: "Tags",
			URL:  s.siteURL + "/tags",
		},
		{
			Type: "ListItem",
			Name: tag.Name,
			URL:  s.siteURL + "/tag/" + tag.Slug,
		},
	}

	return s.GenerateBreadcrumbSchema(ctx, items)
}

func (s *SchemaGenerator) GenerateBreadcrumbPage(ctx context.Context, page *models.Page) (string, error) {
	items := []BreadcrumbItem{
		{
			Type: "ListItem",
			Name: "Home",
			URL:  s.siteURL,
		},
		{
			Type: "ListItem",
			Name: page.Title,
			URL:  s.siteURL + "/page/" + page.Slug,
		},
	}

	return s.GenerateBreadcrumbSchema(ctx, items)
}

func (s *SchemaGenerator) RenderJSONLD(schema string) string {
	return fmt.Sprintf(`<script type="application/ld+json">%s</script>`, schema)
}
