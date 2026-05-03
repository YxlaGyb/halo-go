package tantivy_test

import (
	"os"
	"path/filepath"
	"testing"

	tantivy "github.com/anyproto/tantivy-go"
)

func TestTantivyBasic(t *testing.T) {
	err := tantivy.LibInit(true, false)
	if err != nil {
		t.Fatalf("failed to init tantivy lib: %v", err)
	}

	tmpDir, err := os.MkdirTemp("", "tantivy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	indexPath := filepath.Join(tmpDir, "index")

	builder, err := tantivy.NewSchemaBuilder()
	if err != nil {
		t.Fatalf("failed to create schema builder: %v", err)
	}

	err = builder.AddTextField(
		"title",
		true,
		true,
		false,
		tantivy.IndexRecordOptionWithFreqsAndPositions,
		tantivy.TokenizerSimple,
	)
	if err != nil {
		t.Fatalf("failed to add title field: %v", err)
	}

	err = builder.AddTextField(
		"body",
		true,
		true,
		false,
		tantivy.IndexRecordOptionWithFreqsAndPositions,
		tantivy.TokenizerSimple,
	)
	if err != nil {
		t.Fatalf("failed to add body field: %v", err)
	}

	err = builder.AddTextField(
		"id",
		true,
		false,
		false,
		tantivy.IndexRecordOptionBasic,
		tantivy.TokenizerRaw,
	)
	if err != nil {
		t.Fatalf("failed to add id field: %v", err)
	}

	schema, err := builder.BuildSchema()
	if err != nil {
		t.Fatalf("failed to build schema: %v", err)
	}

	ctx, err := tantivy.NewTantivyContextWithSchema(indexPath, schema)
	if err != nil {
		t.Fatalf("failed to create tantivy context: %v", err)
	}
	defer ctx.Close()

	err = ctx.RegisterTextAnalyzerSimple(tantivy.TokenizerSimple, 40, tantivy.English)
	if err != nil {
		t.Fatalf("failed to register text analyzer: %v", err)
	}

	err = ctx.RegisterTextAnalyzerRaw(tantivy.TokenizerRaw)
	if err != nil {
		t.Fatalf("failed to register raw tokenizer: %v", err)
	}

	doc := tantivy.NewDocument()
	if doc == nil {
		t.Fatalf("failed to create document")
	}

	err = doc.AddField("Test Title", ctx, "title")
	if err != nil {
		t.Fatalf("failed to add title field: %v", err)
	}

	err = doc.AddField("This is a test document body", ctx, "body")
	if err != nil {
		t.Fatalf("failed to add body field: %v", err)
	}

	err = doc.AddField("1", ctx, "id")
	if err != nil {
		t.Fatalf("failed to add id field: %v", err)
	}

	err = ctx.AddAndConsumeDocuments(doc)
	if err != nil {
		t.Fatalf("failed to add document: %v", err)
	}

	numDocs, err := ctx.NumDocs()
	if err != nil {
		t.Fatalf("failed to get num docs: %v", err)
	}
	if numDocs != 1 {
		t.Fatalf("expected 1 document, got %d", numDocs)
	}

	sCtx := tantivy.NewSearchContextBuilder().
		SetQuery("test").
		SetDocsLimit(10).
		AddFieldDefaultWeight("title").
		AddFieldDefaultWeight("body").
		Build()

	result, err := ctx.Search(sCtx)
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}
	defer result.Free()

	size, err := result.GetSize()
	if err != nil {
		t.Fatalf("failed to get result size: %v", err)
	}

	if size == 0 {
		t.Error("expected to find at least one document")
	}

	t.Logf("Found %d documents", size)

	for i := uint64(0); i < size; i++ {
		doc, err := result.Get(i)
		if err != nil {
			t.Fatalf("failed to get document %d: %v", i, err)
		}
		jsonStr, err := doc.ToJson(ctx, "id", "title", "body")
		if err != nil {
			t.Fatalf("failed to get document json: %v", err)
		}
		t.Logf("Document %d: %s", i, jsonStr)
		doc.Free()
	}
}
