package search

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/standard"
	"github.com/blevesearch/bleve/v2/mapping"
	"github.com/blevesearch/bleve/v2/search/query"
	"github.com/rs/zerolog/log"
)

type SearchEngine interface {
	Available() bool
	AddOrUpdate(docs []*Document) error
	Delete(ids []string) error
	DeleteAll() error
	Search(opt *SearchOption) (*SearchResult, error)
	Close() error
}

type BleveSearchEngine struct {
	indexPath string
	index     bleve.Index
	mu        sync.RWMutex
}

func NewBleveSearchEngine(dataDir string) (*BleveSearchEngine, error) {
	indexPath := filepath.Join(dataDir, "search", "index.bleve")
	
	if err := os.MkdirAll(filepath.Dir(indexPath), 0755); err != nil {
		return nil, err
	}

	engine := &BleveSearchEngine{
		indexPath: indexPath,
	}

	if err := engine.openOrCreate(); err != nil {
		return nil, err
	}

	log.Info().Str("path", indexPath).Msg("Initialized bleve search engine")
	return engine, nil
}

func (e *BleveSearchEngine) openOrCreate() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, err := os.Stat(e.indexPath); os.IsNotExist(err) {
		indexMapping := e.createIndexMapping()
		index, err := bleve.New(e.indexPath, indexMapping)
		if err != nil {
			return err
		}
		e.index = index
		return nil
	}

	index, err := bleve.Open(e.indexPath)
	if err != nil {
		return err
	}
	e.index = index
	return nil
}

func (e *BleveSearchEngine) createIndexMapping() mapping.IndexMapping {
	docMapping := bleve.NewDocumentMapping()

	titleField := bleve.NewTextFieldMapping()
	titleField.Analyzer = standard.Name
	titleField.Store = true
	docMapping.AddFieldMappingsAt("title", titleField)

	descField := bleve.NewTextFieldMapping()
	descField.Analyzer = standard.Name
	descField.Store = true
	docMapping.AddFieldMappingsAt("description", descField)

	contentField := bleve.NewTextFieldMapping()
	contentField.Analyzer = standard.Name
	contentField.Store = false
	docMapping.AddFieldMappingsAt("content", contentField)

	permalinkField := bleve.NewTextFieldMapping()
	permalinkField.Store = true
	docMapping.AddFieldMappingsAt("permalink", permalinkField)

	idField := bleve.NewTextFieldMapping()
	idField.Store = true
	docMapping.AddFieldMappingsAt("id", idField)

	indexMapping := bleve.NewIndexMapping()
	indexMapping.DefaultMapping = docMapping
	indexMapping.DefaultAnalyzer = standard.Name

	return indexMapping
}

func (e *BleveSearchEngine) Available() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.index != nil
}

func (e *BleveSearchEngine) AddOrUpdate(docs []*Document) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.index == nil {
		return nil
	}

	batch := e.index.NewBatch()
	for _, doc := range docs {
		if err := batch.Index(doc.ID, doc); err != nil {
			return err
		}
	}

	return e.index.Batch(batch)
}

func (e *BleveSearchEngine) Delete(ids []string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.index == nil {
		return nil
	}

	batch := e.index.NewBatch()
	for _, id := range ids {
		batch.Delete(id)
	}

	return e.index.Batch(batch)
}

func (e *BleveSearchEngine) DeleteAll() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.index == nil {
		return nil
	}

	e.index.Close()
	os.RemoveAll(e.indexPath)
	
	return e.openOrCreate()
}

func (e *BleveSearchEngine) Search(opt *SearchOption) (*SearchResult, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.index == nil {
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

	query := bleve.NewDisjunctionQuery([]query.Query{
		bleve.NewMatchQuery(opt.Keyword),
		bleve.NewFuzzyQuery(opt.Keyword),
	})

	searchRequest := bleve.NewSearchRequest(query)
	searchRequest.Size = opt.Limit
	searchRequest.Fields = []string{"id", "title", "description", "permalink"}

	searchResult, err := e.index.Search(searchRequest)
	if err != nil {
		return nil, err
	}

	hits := make([]SearchHit, 0, len(searchResult.Hits))
	for _, hit := range searchResult.Hits {
		h := SearchHit{
			ID: getStringField(hit, "id"),
		}
		
		if title, ok := hit.Fields["title"].(string); ok {
			h.Title = title
		}
		if desc, ok := hit.Fields["description"].(string); ok {
			h.Description = desc
		}
		if permalink, ok := hit.Fields["permalink"].(string); ok {
			h.Permalink = permalink
		}
		
		hits = append(hits, h)
	}

	return &SearchResult{
		Keyword: opt.Keyword,
		Limit:   opt.Limit,
		Total:   int64(searchResult.Total),
		Hits:    hits,
	}, nil
}

func getStringField(hit *bleve.SearchHit, field string) string {
	if v, ok := hit.Fields[field].(string); ok {
		return v
	}
	return ""
}

func (e *BleveSearchEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.index != nil {
		err := e.index.Close()
		e.index = nil
		return err
	}
	return nil
}

func (e *BleveSearchEngine) Rebuild(docs []*Document) error {
	if err := e.DeleteAll(); err != nil {
		return err
	}
	return e.AddOrUpdate(docs)
}
