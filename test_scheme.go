package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

func main() {
	// Simulate what scheme.NewInstance does
	typeOf := reflect.TypeOf(content.Post{})
	fmt.Printf("typeOf: %v\n", typeOf)
	
	value := reflect.New(typeOf)
	fmt.Printf("value type: %v\n", value.Type())
	
	ext, ok := value.Interface().(resource.Extension)
	if !ok {
		fmt.Printf("Type does not implement Extension interface\n")
		return
	}
	
	// Simulate what store.List does
	jsonData := `{"apiVersion":"content.halo.run/v1alpha1","kind":"Post","metadata":{"name":"test"},"spec":{"title":"Test Title","slug":"test-slug"}}`
	if err := json.Unmarshal([]byte(jsonData), ext); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	post := ext.(*content.Post)
	fmt.Printf("Title: '%s'\n", post.Spec.Title)
	fmt.Printf("Slug: '%s'\n", post.Spec.Slug)
}
