package handlers

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type SearchRequest struct {
	Keyword          string `json:"keyword"`
	Limit            int    `json:"limit"`
	HighlightPreTag  string `json:"highlightPreTag"`
	HighlightPostTag string `json:"highlightPostTag"`
}

type SearchHit struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Permalink   string `json:"permalink"`
}

type SearchResult struct {
	Hits []SearchHit `json:"hits"`
}

func SearchPosts(c *gin.Context, client resource.ExtensionClient) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Limit <= 0 {
		req.Limit = 10
	}

	// Get all published posts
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

	extensions, err := client.List(context.Background(), postGVK, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	keyword := strings.ToLower(req.Keyword)
	var hits []SearchHit

	for _, ext := range extensions {
		if post, ok := ext.(*content.Post); ok {
			// Search in title
			title := post.Spec.Title
			content := post.Content()
			excerpt := post.Status.Excerpt
			if excerpt == "" {
				excerpt = post.Spec.Excerpt.Raw
			}

			// Simple search: check if keyword is in title or content
			if strings.Contains(strings.ToLower(title), keyword) ||
				strings.Contains(strings.ToLower(content), keyword) ||
				strings.Contains(strings.ToLower(excerpt), keyword) {

				description := excerpt
				if description == "" && len(content) > 100 {
					description = content[:100] + "..."
				}

				// Highlight keyword in title
				highlightedTitle := highlightKeyword(title, keyword, req.HighlightPreTag, req.HighlightPostTag)
				highlightedDesc := highlightKeyword(description, keyword, req.HighlightPreTag, req.HighlightPostTag)

				hits = append(hits, SearchHit{
					Title:       highlightedTitle,
					Description: highlightedDesc,
					Permalink:   "/post/" + post.Spec.Slug,
				})

				if len(hits) >= req.Limit {
					break
				}
			}
		}
	}

	result := SearchResult{
		Hits: hits,
	}

	c.JSON(http.StatusOK, result)
}

func highlightKeyword(text, keyword, preTag, postTag string) string {
	if keyword == "" {
		return text
	}
	// Simple case-insensitive replace
	lowerText := strings.ToLower(text)
	lowerKeyword := strings.ToLower(keyword)

	var result strings.Builder
	lastIndex := 0
	for {
		index := strings.Index(lowerText[lastIndex:], lowerKeyword)
		if index == -1 {
			result.WriteString(text[lastIndex:])
			break
		}
		index += lastIndex
		result.WriteString(text[lastIndex:index])
		result.WriteString(preTag)
		result.WriteString(text[index : index+len(keyword)])
		result.WriteString(postTag)
		lastIndex = index + len(keyword)
	}
	return result.String()
}
