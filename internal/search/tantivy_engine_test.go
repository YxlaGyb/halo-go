package search

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func skipIfNoTantivy(t *testing.T) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "tantivy-check-*")
	if err != nil {
		t.Skip("failed to create temp dir for tantivy check")
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Skipf("tantivy not available: %v", err)
	}
	engine.Close()
}

func TestTantivySearchEngine_AddOrUpdate(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	docs := []*Document{
		{
			ID:          "post-1",
			Title:       "Hello World",
			Description: "First post",
			Content:     "This is my first blog post about programming",
			Permalink:   "/posts/hello-world",
		},
		{
			ID:          "post-2",
			Title:       "Go Programming",
			Description: "Learning Go",
			Content:     "Go is a great programming language for backend development",
			Permalink:   "/posts/go-programming",
		},
	}

	if err := engine.AddOrUpdate(docs); err != nil {
		t.Fatalf("failed to add documents: %v", err)
	}

	if !engine.Available() {
		t.Error("engine should be available after adding documents")
	}
}

func TestTantivySearchEngine_Search(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	docs := []*Document{
		{
			ID:          "post-1",
			Title:       "Hello World",
			Description: "First post",
			Content:     "This is my first blog post about programming",
			Permalink:   "/posts/hello-world",
		},
		{
			ID:          "post-2",
			Title:       "Go Programming",
			Description: "Learning Go language",
			Content:     "Go is a great programming language for backend development",
			Permalink:   "/posts/go-programming",
		},
		{
			ID:          "post-3",
			Title:       "Rust vs Go",
			Description: "Comparing languages",
			Content:     "A detailed comparison between Rust and Go programming languages",
			Permalink:   "/posts/rust-vs-go",
		},
	}

	if err := engine.AddOrUpdate(docs); err != nil {
		t.Fatalf("failed to add documents: %v", err)
	}

	tests := []struct {
		name          string
		keyword       string
		expectHits    bool
		minHits       int
	}{
		{
			name:       "search for programming",
			keyword:    "programming",
			expectHits: true,
			minHits:    2,
		},
		{
			name:       "search for Go",
			keyword:    "Go",
			expectHits: true,
			minHits:    2,
		},
		{
			name:       "search for nonexistent",
			keyword:    "xyznonexistent",
			expectHits: false,
			minHits:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := engine.Search(&SearchOption{
				Keyword: tt.keyword,
				Limit:   10,
			})
			if err != nil {
				t.Fatalf("failed to search: %v", err)
			}

			if result.Keyword != tt.keyword {
				t.Errorf("expected keyword %s, got %s", tt.keyword, result.Keyword)
			}

			if tt.expectHits && len(result.Hits) < tt.minHits {
				t.Errorf("expected at least %d hits, got %d", tt.minHits, len(result.Hits))
			}

			if !tt.expectHits && len(result.Hits) > 0 {
				t.Errorf("expected no hits, got %d", len(result.Hits))
			}

			t.Logf("Search '%s' found %d hits in %dms", tt.keyword, result.Total, result.ProcessingTimeMillis)
		})
	}
}

func TestTantivySearchEngine_SearchChinese(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	docs := []*Document{
		{
			ID:          "post-1",
			Title:       "你好世界",
			Description: "第一篇文章",
			Content:     "这是我的第一篇博客文章，介绍编程基础知识",
			Permalink:   "/posts/hello-world",
		},
		{
			ID:          "post-2",
			Title:       "Go语言编程",
			Description: "学习Go语言",
			Content:     "Go是一门非常适合后端开发的编程语言",
			Permalink:   "/posts/go-programming",
		},
		{
			ID:          "post-3",
			Title:       "编程语言对比",
			Description: "比较不同编程语言",
			Content:     "本文对比了Rust和Go两种编程语言的特点",
			Permalink:   "/posts/language-comparison",
		},
	}

	if err := engine.AddOrUpdate(docs); err != nil {
		t.Fatalf("failed to add documents: %v", err)
	}

	tests := []struct {
		name       string
		keyword    string
		expectHits bool
	}{
		{
			name:       "search for 编程",
			keyword:    "编程",
			expectHits: true,
		},
		{
			name:       "search for 语言",
			keyword:    "语言",
			expectHits: true,
		},
		{
			name:       "search for Go",
			keyword:    "Go",
			expectHits: true,
		},
		{
			name:       "search for 不存在的词",
			keyword:    "不存在的关键词xyz",
			expectHits: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := engine.Search(&SearchOption{
				Keyword: tt.keyword,
				Limit:   10,
			})
			if err != nil {
				t.Fatalf("failed to search: %v", err)
			}

			if tt.expectHits && len(result.Hits) == 0 {
				t.Errorf("expected hits for keyword '%s', got none", tt.keyword)
			}

			if !tt.expectHits && len(result.Hits) > 0 {
				t.Errorf("expected no hits for keyword '%s', got %d", tt.keyword, len(result.Hits))
			}

			t.Logf("Chinese search '%s' found %d hits in %dms", tt.keyword, result.Total, result.ProcessingTimeMillis)
		})
	}
}

func TestTantivySearchEngine_Delete(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	docs := []*Document{
		{
			ID:          "post-1",
			Title:       "Hello World",
			Description: "First post",
			Content:     "This is my first blog post",
			Permalink:   "/posts/hello-world",
		},
		{
			ID:          "post-2",
			Title:       "Go Programming",
			Description: "Learning Go",
			Content:     "Go is a great programming language",
			Permalink:   "/posts/go-programming",
		},
	}

	if err := engine.AddOrUpdate(docs); err != nil {
		t.Fatalf("failed to add documents: %v", err)
	}

	result, err := engine.Search(&SearchOption{
		Keyword: "programming",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}
	if len(result.Hits) < 2 {
		t.Errorf("expected at least 2 hits before delete, got %d", len(result.Hits))
	}

	if err := engine.Delete([]string{"post-1"}); err != nil {
		t.Fatalf("failed to delete document: %v", err)
	}

	result, err = engine.Search(&SearchOption{
		Keyword: "Hello",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("failed to search after delete: %v", err)
	}

	for _, hit := range result.Hits {
		if hit.ID == "post-1" {
			t.Error("document post-1 should have been deleted")
		}
	}
}

func TestTantivySearchEngine_DeleteAll(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	docs := []*Document{
		{
			ID:          "post-1",
			Title:       "Hello World",
			Content:     "This is my first blog post",
			Permalink:   "/posts/hello-world",
		},
		{
			ID:          "post-2",
			Title:       "Go Programming",
			Content:     "Go is a great programming language",
			Permalink:   "/posts/go-programming",
		},
	}

	if err := engine.AddOrUpdate(docs); err != nil {
		t.Fatalf("failed to add documents: %v", err)
	}

	if err := engine.DeleteAll(); err != nil {
		t.Fatalf("failed to delete all: %v", err)
	}

	result, err := engine.Search(&SearchOption{
		Keyword: "programming",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("failed to search after delete all: %v", err)
	}

	if len(result.Hits) > 0 {
		t.Errorf("expected no hits after delete all, got %d", len(result.Hits))
	}

	if !engine.Available() {
		t.Error("engine should still be available after delete all")
	}
}

func TestTantivySearchEngine_RebuildIndex(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	originalDocs := []*Document{
		{
			ID:          "post-1",
			Title:       "Original Title",
			Content:     "Original content for testing",
			Permalink:   "/posts/original",
		},
	}

	if err := engine.AddOrUpdate(originalDocs); err != nil {
		t.Fatalf("failed to add original documents: %v", err)
	}

	if err := engine.DeleteAll(); err != nil {
		t.Fatalf("failed to delete all: %v", err)
	}

	rebuiltDocs := []*Document{
		{
			ID:          "post-2",
			Title:       "Rebuilt Title",
			Content:     "Rebuilt content after index reconstruction",
			Permalink:   "/posts/rebuilt",
		},
		{
			ID:          "post-3",
			Title:       "Another Rebuilt",
			Content:     "More content for rebuilt index",
			Permalink:   "/posts/another",
		},
	}

	if err := engine.AddOrUpdate(rebuiltDocs); err != nil {
		t.Fatalf("failed to add rebuilt documents: %v", err)
	}

	result, err := engine.Search(&SearchOption{
		Keyword: "Rebuilt",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("failed to search rebuilt index: %v", err)
	}

	if len(result.Hits) < 2 {
		t.Errorf("expected at least 2 hits in rebuilt index, got %d", len(result.Hits))
	}

	for _, hit := range result.Hits {
		if hit.ID == "post-1" {
			t.Error("original document should not exist in rebuilt index")
		}
	}
}

func TestTantivySearchEngine_ConcurrentSearch(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	docs := []*Document{
		{
			ID:          "post-1",
			Title:       "Concurrent Test",
			Content:     "Testing concurrent search operations",
			Permalink:   "/posts/concurrent",
		},
	}

	if err := engine.AddOrUpdate(docs); err != nil {
		t.Fatalf("failed to add documents: %v", err)
	}

	keywords := []string{"Concurrent", "Test", "search", "operations"}
	numGoroutines := 10
	var wg sync.WaitGroup
	errCh := make(chan error, numGoroutines*len(keywords))

	for i := 0; i < numGoroutines; i++ {
		for _, kw := range keywords {
			wg.Add(1)
			go func(keyword string) {
				defer wg.Done()
				result, err := engine.Search(&SearchOption{
					Keyword: keyword,
					Limit:   10,
				})
				if err != nil {
					errCh <- err
					return
				}
				if result.Keyword != keyword {
					errCh <- err
				}
			}(kw)
		}
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			t.Errorf("concurrent search error: %v", err)
		}
	}
}

func TestTantivySearchEngine_Performance(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	numDocs := 100
	docs := make([]*Document, 0, numDocs)
	for i := 0; i < numDocs; i++ {
		docs = append(docs, &Document{
			ID:          filepath.Join("post", string(rune('0'+i%10)), string(rune('0'+i/10))),
			Title:       "Performance Test Document",
			Description: "Testing search performance with many documents",
			Content:     "This is document number in the performance test suite for search engine validation",
			Permalink:   filepath.Join("/posts/perf", string(rune('0'+i%10)), string(rune('0'+i/10))),
		})
	}

	startAdd := time.Now()
	if err := engine.AddOrUpdate(docs); err != nil {
		t.Fatalf("failed to add documents: %v", err)
	}
	addDuration := time.Since(startAdd)
	t.Logf("Added %d documents in %v", numDocs, addDuration)

	searchKeywords := []string{"performance", "test", "document", "search"}
	totalSearchTime := time.Duration(0)

	for _, kw := range searchKeywords {
		start := time.Now()
		result, err := engine.Search(&SearchOption{
			Keyword: kw,
			Limit:   10,
		})
		if err != nil {
			t.Fatalf("failed to search: %v", err)
		}
		duration := time.Since(start)
		totalSearchTime += duration

		t.Logf("Search '%s': %d hits in %v (processing: %dms)",
			kw, result.Total, duration, result.ProcessingTimeMillis)
	}

	avgSearchTime := totalSearchTime / time.Duration(len(searchKeywords))
	t.Logf("Average search time: %v", avgSearchTime)

	if avgSearchTime > 100*time.Millisecond {
		t.Logf("Warning: average search time is high: %v", avgSearchTime)
	}
}

func TestTantivySearchEngine_UpdateDocument(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	originalDoc := &Document{
		ID:          "post-1",
		Title:       "Original Title",
		Content:     "Original content",
		Permalink:   "/posts/original",
	}

	if err := engine.AddOrUpdate([]*Document{originalDoc}); err != nil {
		t.Fatalf("failed to add original document: %v", err)
	}

	result, err := engine.Search(&SearchOption{
		Keyword: "Original",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}
	if len(result.Hits) == 0 {
		t.Error("expected to find original document")
	}

	updatedDoc := &Document{
		ID:          "post-1",
		Title:       "Updated Title",
		Content:     "Updated content with new information",
		Permalink:   "/posts/updated",
	}

	if err := engine.AddOrUpdate([]*Document{updatedDoc}); err != nil {
		t.Fatalf("failed to update document: %v", err)
	}

	result, err = engine.Search(&SearchOption{
		Keyword: "Updated",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("failed to search after update: %v", err)
	}

	found := false
	for _, hit := range result.Hits {
		if hit.ID == "post-1" {
			found = true
			if hit.Title != "Updated Title" {
				t.Errorf("expected updated title, got %s", hit.Title)
			}
		}
	}

	if !found {
		t.Error("expected to find updated document")
	}

	result, err = engine.Search(&SearchOption{
		Keyword: "Original",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("failed to search for original: %v", err)
	}

	for _, hit := range result.Hits {
		if hit.ID == "post-1" && hit.Title == "Original Title" {
			t.Error("document should have been updated, not duplicated")
		}
	}
}

func TestTantivySearchEngine_EmptyOperations(t *testing.T) {
	skipIfNoTantivy(t)

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	engine, err := NewTantivySearchEngine(tmpDir)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	if err := engine.AddOrUpdate(nil); err != nil {
		t.Errorf("expected no error for nil docs, got: %v", err)
	}

	if err := engine.AddOrUpdate([]*Document{}); err != nil {
		t.Errorf("expected no error for empty docs, got: %v", err)
	}

	if err := engine.Delete(nil); err != nil {
		t.Errorf("expected no error for nil ids, got: %v", err)
	}

	if err := engine.Delete([]string{}); err != nil {
		t.Errorf("expected no error for empty ids, got: %v", err)
	}

	result, err := engine.Search(&SearchOption{
		Keyword: "nonexistent",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("failed to search empty index: %v", err)
	}
	if len(result.Hits) != 0 {
		t.Errorf("expected no hits in empty index, got %d", len(result.Hits))
	}
}
