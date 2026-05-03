package installer

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
)

type ResourceMetadata struct {
	Name string `yaml:"name"`
}

type Resource struct {
	APIVersion string                 `yaml:"apiVersion"`
	Kind       string                 `yaml:"kind"`
	Metadata   ResourceMetadata       `yaml:"metadata"`
	Spec       map[string]interface{} `yaml:"spec"`
}

type DataLoader struct {
	client       resource.ExtensionClient
	username     string
	timestamp    string
	snapshotMap  map[string]string
	categoryMap  map[string]string
	tagMap       map[string]string
	menuItemMap  map[string]string
}

func NewDataLoader(client resource.ExtensionClient, username string) *DataLoader {
	return &DataLoader{
		client:      client,
		username:    username,
		timestamp:   time.Now().Format("2006-01-02 15:04:05"),
		snapshotMap: make(map[string]string),
		categoryMap: make(map[string]string),
		tagMap:      make(map[string]string),
		menuItemMap: make(map[string]string),
	}
}

func (l *DataLoader) LoadFromYAML(yamlData []byte) error {
	resources, err := l.parseYAML(yamlData)
	if err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	if err := l.loadResources(resources); err != nil {
		return fmt.Errorf("failed to load resources: %w", err)
	}

	return nil
}

func (l *DataLoader) parseYAML(yamlData []byte) ([]Resource, error) {
	var resources []Resource

	sections := strings.Split(string(yamlData), "---")

	for _, section := range sections {
		section = strings.TrimSpace(section)
		if section == "" {
			continue
		}

		var resource Resource
		if err := yaml.Unmarshal([]byte(section), &resource); err != nil {
			return nil, fmt.Errorf("failed to parse resource: %w", err)
		}

		resources = append(resources, resource)
	}

	return resources, nil
}

func (l *DataLoader) loadResources(resources []Resource) error {
	categoryResources := []Resource{}
	tagResources := []Resource{}
	snapshotResources := []Resource{}
	postResources := []Resource{}
	pageResources := []Resource{}
	menuItemResources := []Resource{}
	menuResources := []Resource{}

	for _, res := range resources {
		switch res.Kind {
		case "Category":
			categoryResources = append(categoryResources, res)
		case "Tag":
			tagResources = append(tagResources, res)
		case "Snapshot":
			snapshotResources = append(snapshotResources, res)
		case "Post":
			postResources = append(postResources, res)
		case "SinglePage":
			pageResources = append(pageResources, res)
		case "MenuItem":
			menuItemResources = append(menuItemResources, res)
		case "Menu":
			menuResources = append(menuResources, res)
		}
	}

	ctx := context.Background()

	if err := l.loadCategories(ctx, categoryResources); err != nil {
		return err
	}

	if err := l.loadTags(ctx, tagResources); err != nil {
		return err
	}

	if err := l.loadSnapshots(ctx, snapshotResources); err != nil {
		return err
	}

	if err := l.loadPosts(ctx, postResources); err != nil {
		return err
	}

	if err := l.loadPages(ctx, pageResources); err != nil {
		return err
	}

	if err := l.loadMenus(ctx, menuResources, menuItemResources); err != nil {
		return err
	}

	return nil
}

func (l *DataLoader) loadCategories(ctx context.Context, resources []Resource) error {
	for _, res := range resources {
		slug := getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		name := res.Metadata.Name
		existingCategory := &content.Category{}
		err := l.client.Get(ctx, name, existingCategory)
		if err != nil {
			category := content.NewCategory(name)
			category.Spec = content.CategorySpec{
				DisplayName:  getString(res.Spec, "displayName"),
				Slug:         slug,
				Description:  getString(res.Spec, "description"),
				Cover:        getString(res.Spec, "cover"),
				Priority:     getInt(res.Spec, "priority"),
			}

			if err := l.client.Create(ctx, category); err != nil {
				return fmt.Errorf("failed to create category: %w", err)
			}

			l.categoryMap[res.Metadata.Name] = name
		} else {
			l.categoryMap[res.Metadata.Name] = existingCategory.Metadata.Name
		}
	}
	return nil
}

func (l *DataLoader) loadTags(ctx context.Context, resources []Resource) error {
	for _, res := range resources {
		slug := getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		name := res.Metadata.Name
		existingTag := &content.Tag{}
		err := l.client.Get(ctx, name, existingTag)
		if err != nil {
			tag := content.NewTag(name)
			tag.Spec = content.TagSpec{
				DisplayName: getString(res.Spec, "displayName"),
				Slug:        slug,
				Cover:       getString(res.Spec, "cover"),
			}

			if err := l.client.Create(ctx, tag); err != nil {
				return fmt.Errorf("failed to create tag: %w", err)
			}

			l.tagMap[res.Metadata.Name] = name
		} else {
			l.tagMap[res.Metadata.Name] = existingTag.Metadata.Name
		}
	}
	return nil
}

func (l *DataLoader) loadSnapshots(ctx context.Context, resources []Resource) error {
	userName := l.username

	for _, res := range resources {
		name := res.Metadata.Name
		snap := content.NewSnapshot(name)
		snap.Spec = content.SnapshotSpec{
			RawContent:  replaceVariables(getString(res.Spec, "rawPatch"), l.username, l.timestamp),
			Content:     replaceVariables(getString(res.Spec, "contentPatch"), l.username, l.timestamp),
			RawType:     getString(res.Spec, "rawType"),
			Owner:       userName,
		}

		if err := l.client.Create(ctx, snap); err != nil {
			return fmt.Errorf("failed to create snapshot: %w", err)
		}

		l.snapshotMap[res.Metadata.Name] = name
	}
	return nil
}

func (l *DataLoader) loadPosts(ctx context.Context, resources []Resource) error {
	userName := l.username

	for _, res := range resources {
		slug := getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		name := res.Metadata.Name
		existingPost := content.NewPost(name)
		err := l.client.Get(ctx, name, existingPost)
		if err != nil {
			post := content.NewPost(name)
			post.Spec = content.PostSpec{
				Title:           getString(res.Spec, "title"),
				Slug:            slug,
				ReleaseSnapshot: l.snapshotMap[getString(res.Spec, "releaseSnapshot")],
				HeadSnapshot:    l.snapshotMap[getString(res.Spec, "headSnapshot")],
				BaseSnapshot:    l.snapshotMap[getString(res.Spec, "baseSnapshot")],
				Owner:           userName,
				Cover:           getString(res.Spec, "cover"),
				Deleted:         getBool(res.Spec, "deleted"),
				Publish:         true,
				Pinned:          getBool(res.Spec, "pinned"),
				Excerpt: content.PostExcerpt{
					AutoGenerate: true,
					Raw:          getString(res.Spec, "excerpt.raw"),
				},
			}

			categoryNames := getStringSlice(res.Spec, "categories")
			post.Spec.Categories = make([]string, 0)
			for _, catName := range categoryNames {
				if name, ok := l.categoryMap[catName]; ok {
					post.Spec.Categories = append(post.Spec.Categories, name)
				}
			}

			tagNames := getStringSlice(res.Spec, "tags")
			post.Spec.Tags = make([]string, 0)
			for _, tagName := range tagNames {
				if name, ok := l.tagMap[tagName]; ok {
					post.Spec.Tags = append(post.Spec.Tags, name)
				}
			}

			post.SetPublished(true)

			if err := l.client.Create(ctx, post); err != nil {
				return fmt.Errorf("failed to create post: %w", err)
			}
		}
	}
	return nil
}

func (l *DataLoader) loadPages(ctx context.Context, resources []Resource) error {
	userName := l.username

	for _, res := range resources {
		slug := getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		name := res.Metadata.Name
		existingPage := content.NewSinglePage(name)
		err := l.client.Get(ctx, name, existingPage)
		if err != nil {
			page := content.NewSinglePage(name)
			page.Spec = content.SinglePageSpec{
				Title:           getString(res.Spec, "title"),
				Slug:            slug,
				ReleaseSnapshot: l.snapshotMap[getString(res.Spec, "releaseSnapshot")],
				HeadSnapshot:    l.snapshotMap[getString(res.Spec, "headSnapshot")],
				BaseSnapshot:    l.snapshotMap[getString(res.Spec, "baseSnapshot")],
				Owner:           userName,
				Cover:           getString(res.Spec, "cover"),
				Publish:         true,
				Excerpt: content.PostExcerpt{
					AutoGenerate: true,
				},
			}

			if err := l.client.Create(ctx, page); err != nil {
				return fmt.Errorf("failed to create page: %w", err)
			}
		}
	}
	return nil
}

func (l *DataLoader) loadMenus(ctx context.Context, menuResources []Resource, menuItemResources []Resource) error {
	menuItemMap := make(map[string]core.MenuItem)
	
	for _, res := range menuItemResources {
		name := res.Metadata.Name
		menuItem := core.MenuItem{
			Name:        name,
			DisplayName: getString(res.Spec, "displayName"),
			Href:        getString(res.Spec, "href"),
			Priority:    getInt(res.Spec, "priority"),
		}
		menuItemMap[name] = menuItem
		l.menuItemMap[name] = name
	}

	for _, res := range menuResources {
		slug := getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		name := res.Metadata.Name
		existingMenu := &core.Menu{}
		err := l.client.Get(ctx, name, existingMenu)
		if err != nil {
			menu := core.NewMenu(name)
			
			menuItemNames := getStringSlice(res.Spec, "menuItems")
			menuItems := make([]core.MenuItem, 0)
			for i, itemName := range menuItemNames {
				if item, ok := menuItemMap[itemName]; ok {
					item.Priority = i
					menuItems = append(menuItems, item)
				}
			}

			menu.Spec = core.MenuSpec{
				DisplayName: getString(res.Spec, "displayName"),
				MenuItems:   menuItems,
			}

			if err := l.client.Create(ctx, menu); err != nil {
				return fmt.Errorf("failed to create menu: %w", err)
			}
		}
	}
	return nil
}
