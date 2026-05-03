package search

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	tantivy "github.com/anyproto/tantivy-go"
	"github.com/rs/zerolog/log"
)

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

const (
	tokenizerJieba = "jieba"
	tokenizerRaw   = "raw"

	fieldID          = "id"
	fieldTitle       = "title"
	fieldDescription = "description"
	fieldContent     = "content"
	fieldPermalink   = "permalink"
	fieldPublished   = "published"
	fieldExposed     = "exposed"
	fieldRecycled    = "recycled"
	fieldType        = "docType"
	fieldOwnerName   = "ownerName"
	fieldTags        = "tags"
	fieldCategories  = "categories"
)

type TantivySearchEngine struct {
	indexPath string
	ctx       *tantivy.TantivyContext
	mu        sync.RWMutex
}

func NewTantivySearchEngine(dataDir string) (*TantivySearchEngine, error) {
	if err := tantivy.LibInit(true, false); err != nil {
		return nil, fmt.Errorf("failed to init tantivy lib: %w", err)
	}

	indexPath := filepath.Join(dataDir, "search", "index.tantivy")

	if err := os.MkdirAll(filepath.Dir(indexPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create index directory: %w", err)
	}

	engine := &TantivySearchEngine{
		indexPath: indexPath,
	}

	if err := engine.openOrCreate(); err != nil {
		return nil, fmt.Errorf("failed to open or create index: %w", err)
	}

	log.Info().Str("path", indexPath).Msg("Initialized tantivy search engine with jieba tokenizer")
	return engine, nil
}

func (e *TantivySearchEngine) openOrCreate() error {
	schema, err := e.createSchema()
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	ctx, err := tantivy.NewTantivyContextWithSchema(e.indexPath, schema)
	if err != nil {
		return fmt.Errorf("failed to create tantivy context: %w", err)
	}

	if err := e.registerAnalyzers(ctx); err != nil {
		ctx.Close()
		return fmt.Errorf("failed to register analyzers: %w", err)
	}

	e.ctx = ctx
	return nil
}

func (e *TantivySearchEngine) createSchema() (*tantivy.Schema, error) {
	builder, err := tantivy.NewSchemaBuilder()
	if err != nil {
		return nil, err
	}

	err = builder.AddTextField(
		fieldID,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tantivy.TokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add id field: %w", err)
	}

	err = builder.AddTextField(
		fieldTitle,
		true,
		true,
		false,
		tantivy.IndexRecordOptionWithFreqsAndPositions,
		tokenizerJieba,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add title field: %w", err)
	}

	err = builder.AddTextField(
		fieldDescription,
		true,
		true,
		false,
		tantivy.IndexRecordOptionWithFreqsAndPositions,
		tokenizerJieba,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add description field: %w", err)
	}

	err = builder.AddTextField(
		fieldContent,
		true,
		false,
		false,
		tantivy.IndexRecordOptionWithFreqsAndPositions,
		tokenizerJieba,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add content field: %w", err)
	}

	err = builder.AddTextField(
		fieldPermalink,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tantivy.TokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add permalink field: %w", err)
	}

	err = builder.AddTextField(
		fieldPublished,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tantivy.TokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add published field: %w", err)
	}

	err = builder.AddTextField(
		fieldExposed,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tantivy.TokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add exposed field: %w", err)
	}

	err = builder.AddTextField(
		fieldRecycled,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tantivy.TokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add recycled field: %w", err)
	}

	err = builder.AddTextField(
		fieldType,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tantivy.TokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add type field: %w", err)
	}

	err = builder.AddTextField(
		fieldOwnerName,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tantivy.TokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add ownerName field: %w", err)
	}

	err = builder.AddTextField(
		fieldTags,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add tags field: %w", err)
	}

	err = builder.AddTextField(
		fieldCategories,
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tokenizerRaw,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add categories field: %w", err)
	}

	return builder.BuildSchema()
}

func (e *TantivySearchEngine) registerAnalyzers(ctx *tantivy.TantivyContext) error {
	if err := ctx.RegisterTextAnalyzerJieba(tokenizerJieba, 10000); err != nil {
		return fmt.Errorf("failed to register jieba tokenizer: %w", err)
	}

	if err := ctx.RegisterTextAnalyzerRaw(tokenizerRaw); err != nil {
		return fmt.Errorf("failed to register raw tokenizer: %w", err)
	}

	return nil
}

func (e *TantivySearchEngine) Available() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.ctx != nil
}

func (e *TantivySearchEngine) AddOrUpdate(docs []*Document) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.ctx == nil {
		return nil
	}

	tantivyDocs := make([]*tantivy.Document, 0, len(docs))
	deleteIDs := make([]string, 0, len(docs))

	for _, doc := range docs {
		tDoc := tantivy.NewDocument()

		if err := tDoc.AddField(doc.ID, e.ctx, fieldID); err != nil {
			tDoc.Free()
			return fmt.Errorf("failed to add id field: %w", err)
		}

		if err := tDoc.AddField(doc.Title, e.ctx, fieldTitle); err != nil {
			tDoc.Free()
			return fmt.Errorf("failed to add title field: %w", err)
		}

		if doc.Description != "" {
			if err := tDoc.AddField(doc.Description, e.ctx, fieldDescription); err != nil {
				tDoc.Free()
				return fmt.Errorf("failed to add description field: %w", err)
			}
		}

		if err := tDoc.AddField(doc.Content, e.ctx, fieldContent); err != nil {
			tDoc.Free()
			return fmt.Errorf("failed to add content field: %w", err)
		}

		if err := tDoc.AddField(doc.Permalink, e.ctx, fieldPermalink); err != nil {
			tDoc.Free()
			return fmt.Errorf("failed to add permalink field: %w", err)
		}

		if err := tDoc.AddField(boolToString(doc.Published), e.ctx, fieldPublished); err != nil {
			tDoc.Free()
			return fmt.Errorf("failed to add published field: %w", err)
		}

		if err := tDoc.AddField(boolToString(doc.Exposed), e.ctx, fieldExposed); err != nil {
			tDoc.Free()
			return fmt.Errorf("failed to add exposed field: %w", err)
		}

		if err := tDoc.AddField(boolToString(doc.Recycled), e.ctx, fieldRecycled); err != nil {
			tDoc.Free()
			return fmt.Errorf("failed to add recycled field: %w", err)
		}

		if doc.Type != "" {
			if err := tDoc.AddField(doc.Type, e.ctx, fieldType); err != nil {
				tDoc.Free()
				return fmt.Errorf("failed to add type field: %w", err)
			}
		}

		if doc.OwnerName != "" {
			if err := tDoc.AddField(doc.OwnerName, e.ctx, fieldOwnerName); err != nil {
				tDoc.Free()
				return fmt.Errorf("failed to add ownerName field: %w", err)
			}
		}

		for _, tag := range doc.Tags {
			if err := tDoc.AddField(tag, e.ctx, fieldTags); err != nil {
				tDoc.Free()
				return fmt.Errorf("failed to add tag field: %w", err)
			}
		}

		for _, category := range doc.Categories {
			if err := tDoc.AddField(category, e.ctx, fieldCategories); err != nil {
				tDoc.Free()
				return fmt.Errorf("failed to add category field: %w", err)
			}
		}

		tantivyDocs = append(tantivyDocs, tDoc)
		deleteIDs = append(deleteIDs, doc.ID)
	}

	if len(tantivyDocs) == 0 {
		return nil
	}

	_, err := e.ctx.BatchAddAndDeleteDocumentsWithOpstamp(tantivyDocs, fieldID, deleteIDs)
	if err != nil {
		return fmt.Errorf("failed to add or update documents: %w", err)
	}

	return e.ctx.ReloadReader()
}

func (e *TantivySearchEngine) Delete(ids []string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.ctx == nil || len(ids) == 0 {
		return nil
	}

	if err := e.ctx.DeleteDocuments(fieldID, ids...); err != nil {
		return fmt.Errorf("failed to delete documents: %w", err)
	}

	return e.ctx.ReloadReader()
}

func (e *TantivySearchEngine) DeleteAll() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.ctx == nil {
		return nil
	}

	e.ctx.Close()
	e.ctx = nil

	if err := os.RemoveAll(e.indexPath); err != nil {
		return fmt.Errorf("failed to remove index directory: %w", err)
	}

	return e.openOrCreate()
}

func (e *TantivySearchEngine) Search(opt *SearchOption) (*SearchResult, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.ctx == nil {
		return &SearchResult{
			Keyword: opt.Keyword,
			Limit:   opt.Limit,
			Total:   0,
			Hits:    []SearchHit{},
		}, nil
	}

	if opt.Limit <= 0 {
		opt.Limit = 10
	}

	startTime := time.Now()

	sCtxBuilder := tantivy.NewSearchContextBuilder().
		SetQuery(opt.Keyword).
		SetDocsLimit(uintptr(opt.Limit)).
		AddField(fieldTitle, 3.0).
		AddField(fieldDescription, 2.0).
		AddField(fieldContent, 1.0)

	sCtx := sCtxBuilder.Build()

	result, err := e.ctx.Search(sCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}
	defer result.Free()

	size, err := result.GetSize()
	if err != nil {
		return nil, fmt.Errorf("failed to get result size: %w", err)
	}

	hits := make([]SearchHit, 0, size)
	for i := uint64(0); i < size; i++ {
		doc, err := result.Get(i)
		if err != nil {
			log.Error().Err(err).Uint64("index", i).Msg("Failed to get document from search result")
			continue
		}

		jsonStr, err := doc.ToJson(e.ctx, fieldID, fieldTitle, fieldDescription, fieldContent, fieldPermalink)
		if err != nil {
			doc.Free()
			log.Error().Err(err).Uint64("index", i).Msg("Failed to convert document to JSON")
			continue
		}

		var hit SearchHit
		if err := json.Unmarshal([]byte(jsonStr), &hit); err != nil {
			doc.Free()
			log.Error().Err(err).Uint64("index", i).Msg("Failed to unmarshal document JSON")
			continue
		}

		hit.Title = highlightText(hit.Title, opt.Keyword, opt.HighlightPreTag, opt.HighlightPostTag)

		description := hit.Description
		if containsKeyword(hit.Content, opt.Keyword) {
			snippet := extractSnippet(hit.Content, opt.Keyword, 80)
			if snippet != "" {
				description = snippet
			}
		}
		hit.Description = highlightText(description, opt.Keyword, opt.HighlightPreTag, opt.HighlightPostTag)

		hits = append(hits, hit)
		doc.Free()
	}

	processingTime := time.Since(startTime).Milliseconds()

	return &SearchResult{
		Keyword:              opt.Keyword,
		Limit:                opt.Limit,
		Total:                int64(size),
		Hits:                 hits,
		ProcessingTimeMillis: processingTime,
	}, nil
}

func highlightText(text, keyword, preTag, postTag string) string {
	if text == "" || keyword == "" {
		return text
	}

	lowerText := strings.ToLower(text)
	lowerKeyword := strings.ToLower(keyword)

	var result strings.Builder
	lastIndex := 0

	for {
		idx := strings.Index(lowerText[lastIndex:], lowerKeyword)
		if idx == -1 {
			result.WriteString(text[lastIndex:])
			break
		}

		actualIdx := lastIndex + idx
		result.WriteString(text[lastIndex:actualIdx])
		result.WriteString(preTag)
		result.WriteString(text[actualIdx : actualIdx+len(keyword)])
		result.WriteString(postTag)
		lastIndex = actualIdx + len(keyword)
	}

	return result.String()
}

func containsKeyword(text, keyword string) bool {
	if text == "" || keyword == "" {
		return false
	}
	return strings.Contains(strings.ToLower(text), strings.ToLower(keyword))
}

func extractSnippet(text, keyword string, contextLen int) string {
	if text == "" || keyword == "" {
		return ""
	}

	cleanText := stripHTMLTags(text)

	textRunes := []rune(cleanText)
	keywordRunes := []rune(keyword)
	lowerTextRunes := []rune(strings.ToLower(cleanText))
	lowerKeywordRunes := []rune(strings.ToLower(keyword))

	idx := -1
	for i := 0; i <= len(lowerTextRunes)-len(lowerKeywordRunes); i++ {
		match := true
		for j := 0; j < len(lowerKeywordRunes); j++ {
			if lowerTextRunes[i+j] != lowerKeywordRunes[j] {
				match = false
				break
			}
		}
		if match {
			idx = i
			break
		}
	}

	if idx == -1 {
		return ""
	}

	start := idx - contextLen
	if start < 0 {
		start = 0
	}

	end := idx + len(keywordRunes) + contextLen
	if end > len(textRunes) {
		end = len(textRunes)
	}

	snippet := string(textRunes[start:end])

	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(textRunes) {
		snippet = snippet + "..."
	}

	return snippet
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

func (e *TantivySearchEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.ctx != nil {
		err := e.ctx.Close()
		e.ctx = nil
		return err
	}
	return nil
}
