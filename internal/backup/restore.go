package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/extension/settings"
	"openolah/internal/models"
)

type RestoreService struct {
	client resource.ExtensionClient
}

func NewRestoreService(client resource.ExtensionClient) *RestoreService {
	return &RestoreService{client: client}
}

func (s *RestoreService) RestoreFromFile(filepath string) error {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	var backupData models.BackupData
	if err := json.Unmarshal(data, &backupData); err != nil {
		return fmt.Errorf("failed to parse backup file: %w", err)
	}

	return s.restoreAll(context.Background(), &backupData)
}

func (s *RestoreService) restoreAll(ctx context.Context, data *models.BackupData) error {
	if err := s.restoreUsers(ctx, data.Users); err != nil {
		return fmt.Errorf("failed to restore users: %w", err)
	}

	if err := s.restoreCategories(ctx, data.Categories); err != nil {
		return fmt.Errorf("failed to restore categories: %w", err)
	}

	if err := s.restoreTags(ctx, data.Tags); err != nil {
		return fmt.Errorf("failed to restore tags: %w", err)
	}

	if err := s.restorePosts(ctx, data.Posts); err != nil {
		return fmt.Errorf("failed to restore posts: %w", err)
	}

	if err := s.restorePages(ctx, data.Pages); err != nil {
		return fmt.Errorf("failed to restore pages: %w", err)
	}

	if err := s.restoreMenus(ctx, data.Menus); err != nil {
		return fmt.Errorf("failed to restore menus: %w", err)
	}

	if err := s.restoreConfigMaps(ctx, data.ConfigMaps); err != nil {
		return fmt.Errorf("failed to restore configMaps: %w", err)
	}

	return nil
}

func (s *RestoreService) restoreUsers(ctx context.Context, users []models.UserBackup) error {
	for _, user := range users {
		existing := &security.User{}
		err := s.client.Get(ctx, user.Name, existing)

		createdAt, _ := time.Parse(time.RFC3339, user.CreatedAt)

		if err != nil {
			newUser := security.NewUser(user.Name)
			newUser.Spec.DisplayName = user.DisplayName
			newUser.Spec.Email = user.Email
			newUser.Spec.Phone = user.Phone
			newUser.Spec.Avatar = user.Avatar
			newUser.Spec.Bio = user.Bio
			newUser.Spec.Disabled = user.Disabled
			newUser.Metadata.CreationTimestamp = createdAt
			if err := s.client.Create(ctx, newUser); err != nil {
				return fmt.Errorf("failed to create user %s: %w", user.Name, err)
			}
		} else {
			existing.Spec.DisplayName = user.DisplayName
			existing.Spec.Email = user.Email
			existing.Spec.Phone = user.Phone
			existing.Spec.Avatar = user.Avatar
			existing.Spec.Bio = user.Bio
			existing.Spec.Disabled = user.Disabled
			if err := s.client.Update(ctx, existing); err != nil {
				return fmt.Errorf("failed to update user %s: %w", user.Name, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restoreCategories(ctx context.Context, categories []models.CategoryBackup) error {
	for _, cat := range categories {
		existing := &content.Category{}
		err := s.client.Get(ctx, cat.Name, existing)

		createdAt, _ := time.Parse(time.RFC3339, cat.CreatedAt)

		if err != nil {
			newCat := content.NewCategory(cat.Name)
			newCat.Spec.DisplayName = cat.DisplayName
			newCat.Spec.Slug = cat.Slug
			newCat.Spec.Description = cat.Description
			newCat.Spec.Cover = cat.Cover
			newCat.Spec.Priority = cat.Priority
			newCat.Spec.ParentName = cat.ParentName
			newCat.Spec.Children = cat.Children
			newCat.Metadata.CreationTimestamp = createdAt
			if err := s.client.Create(ctx, newCat); err != nil {
				return fmt.Errorf("failed to create category %s: %w", cat.Name, err)
			}
		} else {
			existing.Spec.DisplayName = cat.DisplayName
			existing.Spec.Slug = cat.Slug
			existing.Spec.Description = cat.Description
			existing.Spec.Cover = cat.Cover
			existing.Spec.Priority = cat.Priority
			existing.Spec.ParentName = cat.ParentName
			existing.Spec.Children = cat.Children
			if err := s.client.Update(ctx, existing); err != nil {
				return fmt.Errorf("failed to update category %s: %w", cat.Name, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restoreTags(ctx context.Context, tags []models.TagBackup) error {
	for _, tag := range tags {
		existing := &content.Tag{}
		err := s.client.Get(ctx, tag.Name, existing)

		createdAt, _ := time.Parse(time.RFC3339, tag.CreatedAt)

		if err != nil {
			newTag := content.NewTag(tag.Name)
			newTag.Spec.DisplayName = tag.DisplayName
			newTag.Spec.Slug = tag.Slug
			newTag.Spec.Color = tag.Color
			newTag.Spec.Cover = tag.Cover
			newTag.Metadata.CreationTimestamp = createdAt
			if err := s.client.Create(ctx, newTag); err != nil {
				return fmt.Errorf("failed to create tag %s: %w", tag.Name, err)
			}
		} else {
			existing.Spec.DisplayName = tag.DisplayName
			existing.Spec.Slug = tag.Slug
			existing.Spec.Color = tag.Color
			existing.Spec.Cover = tag.Cover
			if err := s.client.Update(ctx, existing); err != nil {
				return fmt.Errorf("failed to update tag %s: %w", tag.Name, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restorePosts(ctx context.Context, posts []models.PostBackup) error {
	for _, post := range posts {
		existing := &content.Post{}
		err := s.client.Get(ctx, post.Name, existing)

		createdAt, _ := time.Parse(time.RFC3339, post.CreatedAt)

		if err != nil {
			newPost := content.NewPost(post.Name)
			newPost.Spec.Title = post.Title
			newPost.Spec.Slug = post.Slug
			newPost.Spec.ReleaseSnapshot = post.ReleaseSnapshot
			newPost.Spec.HeadSnapshot = post.HeadSnapshot
			newPost.Spec.Owner = post.Owner
			newPost.Spec.Cover = post.Cover
			newPost.Spec.Publish = post.Publish
			newPost.Spec.Pinned = post.Pinned
			newPost.Spec.AllowComment = post.AllowComment
			newPost.Spec.Visible = content.VisibleEnum(post.Visible)
			newPost.Spec.Excerpt = content.PostExcerpt{
				AutoGenerate: post.Excerpt == "",
				Raw:          post.Excerpt,
			}
			newPost.Spec.Categories = post.Categories
			newPost.Spec.Tags = post.Tags
			newPost.Metadata.CreationTimestamp = createdAt
			if err := s.client.Create(ctx, newPost); err != nil {
				return fmt.Errorf("failed to create post %s: %w", post.Name, err)
			}
		} else {
			existing.Spec.Title = post.Title
			existing.Spec.Slug = post.Slug
			existing.Spec.ReleaseSnapshot = post.ReleaseSnapshot
			existing.Spec.HeadSnapshot = post.HeadSnapshot
			existing.Spec.Owner = post.Owner
			existing.Spec.Cover = post.Cover
			existing.Spec.Publish = post.Publish
			existing.Spec.Pinned = post.Pinned
			existing.Spec.AllowComment = post.AllowComment
			existing.Spec.Visible = content.VisibleEnum(post.Visible)
			existing.Spec.Excerpt = content.PostExcerpt{
				AutoGenerate: post.Excerpt == "",
				Raw:          post.Excerpt,
			}
			existing.Spec.Categories = post.Categories
			existing.Spec.Tags = post.Tags
			if err := s.client.Update(ctx, existing); err != nil {
				return fmt.Errorf("failed to update post %s: %w", post.Name, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restorePages(ctx context.Context, pages []models.PageBackup) error {
	for _, page := range pages {
		existing := &content.SinglePage{}
		err := s.client.Get(ctx, page.Name, existing)

		createdAt, _ := time.Parse(time.RFC3339, page.CreatedAt)

		if err != nil {
			newPage := content.NewSinglePage(page.Name)
			newPage.Spec.Title = page.Title
			newPage.Spec.Slug = page.Slug
			newPage.Spec.ReleaseSnapshot = page.ReleaseSnapshot
			newPage.Spec.HeadSnapshot = page.HeadSnapshot
			newPage.Spec.Owner = page.Owner
			newPage.Spec.Cover = page.Cover
			newPage.Spec.Publish = page.Publish
			newPage.Spec.Pinned = page.Pinned
			newPage.Spec.AllowComment = page.AllowComment
			newPage.Spec.Visible = content.VisibleEnum(page.Visible)
			newPage.Spec.Excerpt = content.PostExcerpt{
				AutoGenerate: page.Excerpt == "",
				Raw:          page.Excerpt,
			}
			newPage.Metadata.CreationTimestamp = createdAt
			if err := s.client.Create(ctx, newPage); err != nil {
				return fmt.Errorf("failed to create page %s: %w", page.Name, err)
			}
		} else {
			existing.Spec.Title = page.Title
			existing.Spec.Slug = page.Slug
			existing.Spec.ReleaseSnapshot = page.ReleaseSnapshot
			existing.Spec.HeadSnapshot = page.HeadSnapshot
			existing.Spec.Owner = page.Owner
			existing.Spec.Cover = page.Cover
			existing.Spec.Publish = page.Publish
			existing.Spec.Pinned = page.Pinned
			existing.Spec.AllowComment = page.AllowComment
			existing.Spec.Visible = content.VisibleEnum(page.Visible)
			existing.Spec.Excerpt = content.PostExcerpt{
				AutoGenerate: page.Excerpt == "",
				Raw:          page.Excerpt,
			}
			if err := s.client.Update(ctx, existing); err != nil {
				return fmt.Errorf("failed to update page %s: %w", page.Name, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restoreMenus(ctx context.Context, menus []models.MenuBackup) error {
	for _, menu := range menus {
		existing := &core.Menu{}
		err := s.client.Get(ctx, menu.Name, existing)

		createdAt, _ := time.Parse(time.RFC3339, menu.CreatedAt)

		menuItems := s.convertToMenuItems(menu.Items)

		if err != nil {
			newMenu := core.NewMenu(menu.Name)
			newMenu.Spec.DisplayName = menu.DisplayName
			newMenu.Spec.MenuItems = menuItems
			newMenu.Metadata.CreationTimestamp = createdAt
			if err := s.client.Create(ctx, newMenu); err != nil {
				return fmt.Errorf("failed to create menu %s: %w", menu.Name, err)
			}
		} else {
			existing.Spec.DisplayName = menu.DisplayName
			existing.Spec.MenuItems = menuItems
			if err := s.client.Update(ctx, existing); err != nil {
				return fmt.Errorf("failed to update menu %s: %w", menu.Name, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) convertToMenuItems(items []models.MenuItemBackup) []core.MenuItem {
	if len(items) == 0 {
		return nil
	}
	menuItems := make([]core.MenuItem, len(items))
	for i, item := range items {
		menuItems[i] = core.MenuItem{
			Name:        item.Name,
			DisplayName: item.DisplayName,
			Href:        item.Href,
			Target:      item.Target,
			Priority:    item.Priority,
			Children:    s.convertToMenuItems(item.Children),
		}
	}
	return menuItems
}

func (s *RestoreService) restoreConfigMaps(ctx context.Context, configMaps []models.ConfigMapBackup) error {
	for _, cm := range configMaps {
		existing := &settings.ConfigMap{}
		err := s.client.Get(ctx, cm.Name, existing)

		createdAt, _ := time.Parse(time.RFC3339, cm.CreatedAt)

		if err != nil {
			newCm := settings.NewConfigMap(cm.Name)
			newCm.Data = cm.Data
			newCm.Metadata.CreationTimestamp = createdAt
			if err := s.client.Create(ctx, newCm); err != nil {
				return fmt.Errorf("failed to create configMap %s: %w", cm.Name, err)
			}
		} else {
			existing.Data = cm.Data
			if err := s.client.Update(ctx, existing); err != nil {
				return fmt.Errorf("failed to update configMap %s: %w", cm.Name, err)
			}
		}
	}
	return nil
}
