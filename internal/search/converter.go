package search

import (
	"openolah/internal/extension/content"
)

func ConvertPostToDocument(post *content.Post, contentStr string) *Document {
	doc := &Document{
		ID:              DocumentTypePost + "-" + post.Metadata.Name,
		MetadataName:    post.Metadata.Name,
		Title:           post.Spec.Title,
		Description:     post.Status.Excerpt,
		Content:         contentStr,
		Permalink:       post.Status.Permalink,
		Type:            DocumentTypePost,
		OwnerName:       post.GetOwner(),
		Categories:      post.Spec.Categories,
		Tags:            post.Spec.Tags,
		Published:       post.IsPublished(),
		Exposed:         post.Spec.Visible == content.VisiblePublic,
		Recycled:        post.IsRecycled(),
		CreationTimestamp: post.Metadata.CreationTimestamp,
		Annotations:     post.Metadata.Annotations,
	}

	if post.Spec.PublishTime != nil {
		doc.UpdateTimestamp = post.Spec.PublishTime
	}

	if doc.Categories == nil {
		doc.Categories = []string{}
	}
	if doc.Tags == nil {
		doc.Tags = []string{}
	}
	if doc.Annotations == nil {
		doc.Annotations = make(map[string]string)
	}

	return doc
}

func ConvertSinglePageToDocument(page *content.SinglePage, contentStr string) *Document {
	doc := &Document{
		ID:              DocumentTypeSinglePage + "-" + page.Metadata.Name,
		MetadataName:    page.Metadata.Name,
		Title:           page.Spec.Title,
		Description:     page.Status.Excerpt,
		Content:         contentStr,
		Permalink:       page.Status.Permalink,
		Type:            DocumentTypeSinglePage,
		OwnerName:       page.Spec.Owner,
		Published:       page.IsPublished(),
		Exposed:         page.Spec.Visible == content.VisiblePublic,
		Recycled:        page.IsDeleted(),
		CreationTimestamp: page.Metadata.CreationTimestamp,
		Annotations:     page.Metadata.Annotations,
	}

	if page.Spec.PublishTime != nil {
		doc.UpdateTimestamp = page.Spec.PublishTime
	}

	if doc.Annotations == nil {
		doc.Annotations = make(map[string]string)
	}

	return doc
}
