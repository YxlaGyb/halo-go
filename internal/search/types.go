package search

import "time"

type Document struct {
	ID                string
	MetadataName      string
	Title             string
	Description       string
	Content           string
	Permalink         string
	Type              string
	OwnerName         string
	Categories        []string
	Tags              []string
	Published         bool
	Exposed           bool
	Recycled          bool
	CreationTimestamp time.Time
	UpdateTimestamp   *time.Time
	Annotations       map[string]string
}

type SearchOption struct {
	Keyword              string
	Limit                int
	HighlightPreTag      string
	HighlightPostTag     string
	FilterPublished      *bool
	FilterExposed        *bool
	FilterRecycled       *bool
	IncludeTypes         []string
	IncludeOwnerNames    []string
	IncludeTagNames      []string
	IncludeCategoryNames []string
}

type SearchResult struct {
	Keyword              string
	Limit                int
	Total                int64
	Hits                 []SearchHit
	ProcessingTimeMillis int64
}

type SearchHit struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Content     string   `json:"content"`
	Permalink   string   `json:"permalink"`
	Type        string   `json:"docType"`
	OwnerName   string   `json:"ownerName"`
	Categories  []string `json:"categories"`
	Tags        []string `json:"tags"`
}

const (
	DocumentTypePost      = "post.content.halo.run"
	DocumentTypeSinglePage = "singlepage.content.halo.run"
)

const (
	DefaultLimit           = 10
	DefaultHighlightPreTag = "<B>"
	DefaultHighlightPostTag = "</B>"
)

func NewSearchOption(keyword string) *SearchOption {
	return &SearchOption{
		Keyword:          keyword,
		Limit:            DefaultLimit,
		HighlightPreTag:  DefaultHighlightPreTag,
		HighlightPostTag: DefaultHighlightPostTag,
	}
}

func (o *SearchOption) WithLimit(limit int) *SearchOption {
	if limit > 0 && limit <= 1000 {
		o.Limit = limit
	}
	return o
}

func (o *SearchOption) WithHighlight(preTag, postTag string) *SearchOption {
	if preTag != "" {
		o.HighlightPreTag = preTag
	}
	if postTag != "" {
		o.HighlightPostTag = postTag
	}
	return o
}

func (o *SearchOption) WithFilterPublished(published bool) *SearchOption {
	o.FilterPublished = &published
	return o
}

func (o *SearchOption) WithFilterExposed(exposed bool) *SearchOption {
	o.FilterExposed = &exposed
	return o
}

func (o *SearchOption) WithFilterRecycled(recycled bool) *SearchOption {
	o.FilterRecycled = &recycled
	return o
}
