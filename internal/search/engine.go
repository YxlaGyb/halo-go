package search

type SearchEngine interface {
	Available() bool
	AddOrUpdate(docs []*Document) error
	Delete(ids []string) error
	DeleteAll() error
	Search(opt *SearchOption) (*SearchResult, error)
	Close() error
}
