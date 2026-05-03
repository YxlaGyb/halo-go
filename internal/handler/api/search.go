package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"openolah/internal/extension/resource"
	"openolah/internal/search"
	"openolah/internal/service"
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

func SearchPosts(c *gin.Context, engine search.SearchEngine) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to bind search request")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	keyword := strings.TrimSpace(req.Keyword)
	if keyword == "" {
		c.JSON(http.StatusOK, SearchResult{Hits: []SearchHit{}})
		return
	}

	if engine == nil {
		log.Warn().Msg("Search engine is nil")
		c.JSON(http.StatusOK, SearchResult{Hits: []SearchHit{}})
		return
	}

	if !engine.Available() {
		log.Warn().Msg("Search engine is not available")
		c.JSON(http.StatusOK, SearchResult{Hits: []SearchHit{}})
		return
	}

	opt := search.NewSearchOption(keyword)
	opt = opt.WithLimit(req.Limit)
	opt = opt.WithHighlight(req.HighlightPreTag, req.HighlightPostTag)
	opt = opt.WithFilterPublished(true)

	result, err := engine.Search(opt)
	if err != nil {
		log.Error().Err(err).Str("keyword", keyword).Msg("Search failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	hits := make([]SearchHit, 0, len(result.Hits))
	for _, h := range result.Hits {
		hits = append(hits, SearchHit{
			Title:       h.Title,
			Description: h.Description,
			Permalink:   h.Permalink,
		})
	}

	c.JSON(http.StatusOK, SearchResult{Hits: hits})
}

func RebuildIndices(c *gin.Context, engine search.SearchEngine, extClient resource.ExtensionClient) {
	if engine == nil {
		log.Warn().Msg("Search engine is nil")
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "search engine unavailable"})
		return
	}

	if !engine.Available() {
		log.Warn().Msg("Search engine is not available")
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "search engine unavailable"})
		return
	}

	log.Info().Msg("Received index rebuild request")

	c.Status(http.StatusAccepted)

	go rebuildIndicesAsync(engine, extClient)
}

func rebuildIndicesAsync(engine search.SearchEngine, extClient resource.ExtensionClient) {
	start := time.Now()
	log.Info().Msg("Starting index rebuild")

	if err := engine.DeleteAll(); err != nil {
		log.Error().Err(err).Msg("Failed to delete all indices")
		return
	}
	log.Info().Msg("Cleared all existing indices")

	ctx := context.Background()
	postService := service.NewPostService(extClient, nil)
	pageService := service.NewPageService(extClient, nil)
	snapService := service.NewSnapshotService(extClient)

	postCount, pageCount := 0, 0

	opts := resource.ListOptions{
		Page:     1,
		PageSize: 1000,
	}
	posts, _, err := postService.ListPosts(ctx, opts)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list posts for indexing")
	} else {
		var docs []*search.Document
		for _, post := range posts {
			if !post.IsPublished() || post.IsRecycled() {
				continue
			}
			contentStr := ""
			snapshotName := post.Spec.ReleaseSnapshot
			if snapshotName == "" {
				snapshotName = post.Spec.HeadSnapshot
			}
			if snapshotName != "" {
				snap, err := snapService.GetSnapshot(ctx, snapshotName)
				if err == nil {
					contentStr = snap.Spec.Content
				}
			}
			doc := search.ConvertPostToDocument(&post, contentStr)
			docs = append(docs, doc)
		}
		if len(docs) > 0 {
			if err := engine.AddOrUpdate(docs); err != nil {
				log.Error().Err(err).Msg("Failed to index posts")
			} else {
				postCount = len(docs)
				log.Info().Int("count", postCount).Msg("Indexed posts")
			}
		}
	}

	pages, err := pageService.ListPages(ctx, opts)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list pages for indexing")
	} else {
		var docs []*search.Document
		for _, page := range pages {
			if !page.IsPublished() || page.IsDeleted() {
				continue
			}
			contentStr := ""
			snapshotName := page.Spec.ReleaseSnapshot
			if snapshotName == "" {
				snapshotName = page.Spec.HeadSnapshot
			}
			if snapshotName != "" {
				snap, err := snapService.GetSnapshot(ctx, snapshotName)
				if err == nil {
					contentStr = snap.Spec.Content
				}
			}
			doc := search.ConvertSinglePageToDocument(&page, contentStr)
			docs = append(docs, doc)
		}
		if len(docs) > 0 {
			if err := engine.AddOrUpdate(docs); err != nil {
				log.Error().Err(err).Msg("Failed to index pages")
			} else {
				pageCount = len(docs)
				log.Info().Int("count", pageCount).Msg("Indexed pages")
			}
		}
	}

	elapsed := time.Since(start)
	log.Info().
		Int("posts", postCount).
		Int("pages", pageCount).
		Dur("elapsed", elapsed).
		Msg("Index rebuild completed")
}
