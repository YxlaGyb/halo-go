package installer

import (
	"fmt"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"gorm.io/gorm"

	"openolah/internal/models"
	"openolah/internal/snapshot"
)

type ResourceMetadata struct {
	Name string `yaml:"name"`
}

type Resource struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   ResourceMetadata  `yaml:"metadata"`
	Spec       map[string]interface{} `yaml:"spec"`
}

type DataLoader struct {
	db           *gorm.DB
	username     string
	timestamp    string
	snapshotMap  map[string]uint
	categoryMap  map[string]uint
	tagMap       map[string]uint
	menuItemMap  map[string]uint
}

func NewDataLoader(db *gorm.DB, username string) *DataLoader {
	return &DataLoader{
		db:          db,
		username:    username,
		timestamp:   time.Now().Format("2006-01-02 15:04:05"),
		snapshotMap: make(map[string]uint),
		categoryMap: make(map[string]uint),
		tagMap:      make(map[string]uint),
		menuItemMap: make(map[string]uint),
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

	if err := l.loadCategories(categoryResources); err != nil {
		return err
	}

	if err := l.loadTags(tagResources); err != nil {
		return err
	}

	if err := l.loadSnapshots(snapshotResources); err != nil {
		return err
	}

	if err := l.loadPosts(postResources); err != nil {
		return err
	}

	if err := l.loadPages(pageResources); err != nil {
		return err
	}

	if err := l.loadMenuItems(menuItemResources); err != nil {
		return err
	}

	if err := l.loadMenus(menuResources); err != nil {
		return err
	}

	return nil
}

func (l *DataLoader) replaceVariables(content string) string {
	result := content
	result = strings.ReplaceAll(result, "${username}", l.username)
	result = strings.ReplaceAll(result, "${timestamp}", l.timestamp)
	return result
}

func (l *DataLoader) getString(spec map[string]interface{}, key string) string {
	if val, ok := spec[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func (l *DataLoader) getInt(spec map[string]interface{}, key string) int {
	if val, ok := spec[key]; ok {
		switch v := val.(type) {
		case int:
			return v
		case float64:
			return int(v)
		}
	}
	return 0
}

func (l *DataLoader) getBool(spec map[string]interface{}, key string) bool {
	if val, ok := spec[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

func (l *DataLoader) getStringSlice(spec map[string]interface{}, key string) []string {
	if val, ok := spec[key]; ok {
		if slice, ok := val.([]interface{}); ok {
			result := []string{}
			for _, item := range slice {
				if str, ok := item.(string); ok {
					result = append(result, str)
				}
			}
			return result
		}
	}
	return []string{}
}

func (l *DataLoader) loadCategories(resources []Resource) error {
	for _, res := range resources {
		slug := l.getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		var existingCategory models.Category
		if err := l.db.Where("slug = ?", slug).First(&existingCategory).Error; err == gorm.ErrRecordNotFound {
			category := models.Category{
				Name:        l.getString(res.Spec, "displayName"),
				Slug:        slug,
				Description: l.getString(res.Spec, "description"),
				Thumbnail:   l.getString(res.Spec, "cover"),
				Priority:    l.getInt(res.Spec, "priority"),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}

			if err := l.db.Create(&category).Error; err != nil {
				return fmt.Errorf("failed to create category: %w", err)
			}

			l.categoryMap[res.Metadata.Name] = category.ID
		} else {
			l.categoryMap[res.Metadata.Name] = existingCategory.ID
		}
	}
	return nil
}

func (l *DataLoader) loadTags(resources []Resource) error {
	for _, res := range resources {
		slug := l.getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		var existingTag models.Tag
		if err := l.db.Where("slug = ?", slug).First(&existingTag).Error; err == gorm.ErrRecordNotFound {
			tag := models.Tag{
				Name:      l.getString(res.Spec, "displayName"),
				Slug:      slug,
				Thumbnail: l.getString(res.Spec, "cover"),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			if err := l.db.Create(&tag).Error; err != nil {
				return fmt.Errorf("failed to create tag: %w", err)
			}

			l.tagMap[res.Metadata.Name] = tag.ID
		} else {
			l.tagMap[res.Metadata.Name] = existingTag.ID
		}
	}
	return nil
}

func (l *DataLoader) loadSnapshots(resources []Resource) error {
	for _, res := range resources {
		var user models.User
		if err := l.db.Where("username = ?", l.username).First(&user).Error; err != nil {
			return fmt.Errorf("failed to find user: %w", err)
		}

		subjectRef, ok := res.Spec["subjectRef"].(map[string]interface{})
		if !ok {
			continue
		}

		snap := snapshot.Snapshot{
			SubjectRef: snapshot.SubjectRef{
				Group:   l.getString(subjectRef, "group"),
				Version: l.getString(subjectRef, "version"),
				Kind:    l.getString(subjectRef, "kind"),
				Name:    l.getString(subjectRef, "name"),
			},
			RawType:      snapshot.RawType(l.getString(res.Spec, "rawType")),
			RawPatch:     l.replaceVariables(l.getString(res.Spec, "rawPatch")),
			ContentPatch: l.replaceVariables(l.getString(res.Spec, "contentPatch")),
			Owner:        user.ID,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := l.db.Create(&snap).Error; err != nil {
			return fmt.Errorf("failed to create snapshot: %w", err)
		}

		l.snapshotMap[res.Metadata.Name] = snap.ID
	}
	return nil
}

func (l *DataLoader) loadPosts(resources []Resource) error {
	var user models.User
	if err := l.db.Where("username = ?", l.username).First(&user).Error; err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}

	for _, res := range resources {
		slug := l.getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		var existingPost models.Post
		if err := l.db.Where("slug = ?", slug).First(&existingPost).Error; err == gorm.ErrRecordNotFound {
			releaseSnapshotName := l.getString(res.Spec, "releaseSnapshot")
			headSnapshotName := l.getString(res.Spec, "headSnapshot")
			baseSnapshotName := l.getString(res.Spec, "baseSnapshot")

			var releaseSnapshotID, headSnapshotID, baseSnapshotID *uint
			if id, ok := l.snapshotMap[releaseSnapshotName]; ok {
				releaseSnapshotID = &id
			}
			if id, ok := l.snapshotMap[headSnapshotName]; ok {
				headSnapshotID = &id
			}
			if id, ok := l.snapshotMap[baseSnapshotName]; ok {
				baseSnapshotID = &id
			}

			post := models.Post{
				Title:           l.getString(res.Spec, "title"),
				Slug:            slug,
				Status:          "PUBLISHED",
				UserID:          user.ID,
				Thumbnail:       l.getString(res.Spec, "cover"),
				IsTop:           l.getBool(res.Spec, "pinned"),
				Summary:         l.getString(res.Spec, "excerpt.raw"),
				HeadSnapshotID:  headSnapshotID,
				BaseSnapshotID:  baseSnapshotID,
				ReleaseSnapshotID: releaseSnapshotID,
				Deleted:         l.getBool(res.Spec, "deleted"),
				CreatedAt:       time.Now(),
				UpdatedAt:       time.Now(),
			}

			if err := l.db.Create(&post).Error; err != nil {
				return fmt.Errorf("failed to create post: %w", err)
			}

			categoryNames := l.getStringSlice(res.Spec, "categories")
			for _, catName := range categoryNames {
				if catID, ok := l.categoryMap[catName]; ok {
					postCategory := models.PostCategory{
						PostID:     post.ID,
						CategoryID: catID,
					}
					if err := l.db.Create(&postCategory).Error; err != nil {
						return fmt.Errorf("failed to create post category relation: %w", err)
					}
				}
			}

			tagNames := l.getStringSlice(res.Spec, "tags")
			for _, tagName := range tagNames {
				if tagID, ok := l.tagMap[tagName]; ok {
					postTag := models.PostTag{
						PostID: post.ID,
						TagID:  tagID,
					}
					if err := l.db.Create(&postTag).Error; err != nil {
						return fmt.Errorf("failed to create post tag relation: %w", err)
					}
				}
			}
		}
	}
	return nil
}

func (l *DataLoader) loadPages(resources []Resource) error {
	var user models.User
	if err := l.db.Where("username = ?", l.username).First(&user).Error; err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}

	for _, res := range resources {
		slug := l.getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		var existingPage models.Page
		if err := l.db.Where("slug = ?", slug).First(&existingPage).Error; err == gorm.ErrRecordNotFound {
			releaseSnapshotName := l.getString(res.Spec, "releaseSnapshot")
			headSnapshotName := l.getString(res.Spec, "headSnapshot")
			baseSnapshotName := l.getString(res.Spec, "baseSnapshot")

			var releaseSnapshotID, headSnapshotID, baseSnapshotID *uint
			if id, ok := l.snapshotMap[releaseSnapshotName]; ok {
				releaseSnapshotID = &id
			}
			if id, ok := l.snapshotMap[headSnapshotName]; ok {
				headSnapshotID = &id
			}
			if id, ok := l.snapshotMap[baseSnapshotName]; ok {
				baseSnapshotID = &id
			}

			page := models.Page{
				Title:             l.getString(res.Spec, "title"),
				Slug:              slug,
				Status:            "PUBLISHED",
				UserID:            user.ID,
				Thumbnail:         l.getString(res.Spec, "cover"),
				Version:           l.getInt(res.Spec, "version"),
				Visible:           "PUBLIC",
				HeadSnapshotID:    headSnapshotID,
				BaseSnapshotID:    baseSnapshotID,
				ReleaseSnapshotID: releaseSnapshotID,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			}

			if err := l.db.Create(&page).Error; err != nil {
				return fmt.Errorf("failed to create page: %w", err)
			}
		}
	}
	return nil
}

func (l *DataLoader) loadMenuItems(resources []Resource) error {
	for _, res := range resources {
		href := l.getString(res.Spec, "href")
		if href == "" {
			continue
		}

		menuItem := models.MenuItem{
			Name:     l.getString(res.Spec, "displayName"),
			URL:      href,
			Priority: l.getInt(res.Spec, "priority"),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if targetRef, ok := res.Spec["targetRef"].(map[string]interface{}); ok {
			kind := l.getString(targetRef, "kind")
			name := l.getString(targetRef, "name")
			
			menuItem.TargetRef = &models.TargetRef{
				Kind: models.TargetRefKind(kind),
				Name: name,
			}
		}

		if err := l.db.Create(&menuItem).Error; err != nil {
			return fmt.Errorf("failed to create menu item: %w", err)
		}

		l.menuItemMap[res.Metadata.Name] = menuItem.ID
	}
	return nil
}

func (l *DataLoader) loadMenus(resources []Resource) error {
	for _, res := range resources {
		slug := l.getString(res.Spec, "slug")
		if slug == "" {
			continue
		}

		var existingMenu models.Menu
		if err := l.db.Where("slug = ?", slug).First(&existingMenu).Error; err == gorm.ErrRecordNotFound {
			menu := models.Menu{
				Name:      l.getString(res.Spec, "displayName"),
				Slug:      slug,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			if err := l.db.Create(&menu).Error; err != nil {
				return fmt.Errorf("failed to create menu: %w", err)
			}

			menuItemNames := l.getStringSlice(res.Spec, "menuItems")
			for i, itemName := range menuItemNames {
				if itemID, ok := l.menuItemMap[itemName]; ok {
					menuItem := models.MenuItem{}
					if err := l.db.First(&menuItem, itemID).Error; err != nil {
						return fmt.Errorf("failed to find menu item: %w", err)
					}
					
					menuItem.MenuID = menu.ID
					menuItem.Priority = i
					
					if err := l.db.Save(&menuItem).Error; err != nil {
						return fmt.Errorf("failed to update menu item: %w", err)
					}
				}
			}
		}
	}
	return nil
}
