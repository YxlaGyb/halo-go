package main

import (
	"encoding/json"
	"fmt"
	"openolah/internal/extension/content"
)

func main() {
	jsonData := `{"apiVersion":"content.halo.run/v1alpha1","kind":"Post","metadata":{"name":"test"},"spec":{"title":"Test Title","slug":"test-slug"}}`
	post := &content.Post{}
	if err := json.Unmarshal([]byte(jsonData), post); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Title: '%s'\n", post.Spec.Title)
	fmt.Printf("Slug: '%s'\n", post.Spec.Slug)
}
