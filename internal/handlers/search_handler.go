package handlers

import (
	"context"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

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

type searchResult struct {
	post           *content.Post
	titleScore     int
	contentScore   int
	excerptScore   int
	articleContent string
	excerpt        string
}

var htmlTagRegex = regexp.MustCompile(`<[^>]*>`)
var codeBlockRegex = regexp.MustCompile(`(?s)<pre[^>]*>.*?</pre>`)
var inlineCodeRegex = regexp.MustCompile("`[^`]+`")

func stripHTMLTags(html string) string {
	text := codeBlockRegex.ReplaceAllString(html, " ")
	text = inlineCodeRegex.ReplaceAllString(text, " ")
	text = htmlTagRegex.ReplaceAllString(text, " ")
	return text
}

func normalizeSpaces(text string) string {
	return strings.Join(strings.Fields(text), " ")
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

	keyword := strings.ToLower(strings.TrimSpace(req.Keyword))
	if keyword == "" {
		c.JSON(http.StatusOK, SearchResult{Hits: []SearchHit{}})
		return
	}

	if utf8.RuneCountInString(keyword) < 2 {
		c.JSON(http.StatusOK, SearchResult{Hits: []SearchHit{}})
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

	extensions, err := client.List(context.Background(), postGVK, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	keywords := strings.Fields(keyword)
	var results []searchResult

	for _, ext := range extensions {
		if post, ok := ext.(*content.Post); ok {
			var articleContent string
			if post.Spec.HeadSnapshot != "" {
				snapshot := content.NewSnapshot(post.Spec.HeadSnapshot)
				if err := client.Get(context.Background(), post.Spec.HeadSnapshot, snapshot); err == nil {
					articleContent = snapshot.Spec.Content
				}
			}
			if articleContent == "" && post.Spec.ReleaseSnapshot != "" {
				snapshot := content.NewSnapshot(post.Spec.ReleaseSnapshot)
				if err := client.Get(context.Background(), post.Spec.ReleaseSnapshot, snapshot); err == nil {
					articleContent = snapshot.Spec.Content
				}
			}

			excerpt := post.Status.Excerpt
			if excerpt == "" {
				excerpt = post.Spec.Excerpt.Raw
			}

			titleLower := strings.ToLower(post.Spec.Title)
			plainContent := normalizeSpaces(stripHTMLTags(articleContent))
			contentLower := strings.ToLower(plainContent)
			excerptLower := strings.ToLower(excerpt)

			var titleScore, contentScore, excerptScore int
			for _, kw := range keywords {
				titleScore += strings.Count(titleLower, kw) * 10
				contentScore += strings.Count(contentLower, kw)
				excerptScore += strings.Count(excerptLower, kw) * 5
			}

			if titleScore > 0 || contentScore > 0 || excerptScore > 0 {
				results = append(results, searchResult{
					post:           post,
					titleScore:     titleScore,
					contentScore:   contentScore,
					excerptScore:   excerptScore,
					articleContent: plainContent,
					excerpt:        excerpt,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		scoreI := results[i].titleScore + results[i].contentScore + results[i].excerptScore
		scoreJ := results[j].titleScore + results[j].contentScore + results[j].excerptScore
		if scoreI != scoreJ {
			return scoreI > scoreJ
		}
		return results[i].titleScore > results[j].titleScore
	})

	hits := make([]SearchHit, 0, req.Limit)
	for i, r := range results {
		if i >= req.Limit {
			break
		}

		description := r.excerpt
		if description == "" && len(r.articleContent) > 150 {
			description = r.articleContent[:150] + "..."
		}

		highlightedTitle := highlightKeywords(r.post.Spec.Title, keywords, req.HighlightPreTag, req.HighlightPostTag)
		highlightedDesc := highlightKeywords(description, keywords, req.HighlightPreTag, req.HighlightPostTag)

		hits = append(hits, SearchHit{
			Title:       highlightedTitle,
			Description: highlightedDesc,
			Permalink:   "/post/" + r.post.Spec.Slug,
		})
	}

	c.JSON(http.StatusOK, SearchResult{Hits: hits})
}

func highlightKeywords(text string, keywords []string, preTag, postTag string) string {
	if len(keywords) == 0 {
		return text
	}
	result := text
	for _, kw := range keywords {
		result = highlightKeyword(result, kw, preTag, postTag)
	}
	return result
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
