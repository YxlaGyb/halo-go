package backup

import (
	"context"
	"time"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/extension/settings"
	"openolah/internal/models"
)

func (s *BackupService) exportUsers(ctx context.Context) ([]models.UserBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]models.UserBackup, 0, len(exts))
	for _, ext := range exts {
		if user, ok := ext.(*security.User); ok {
			backups = append(backups, models.UserBackup{
				Name:        user.Metadata.Name,
				DisplayName: user.Spec.DisplayName,
				Email:       user.Spec.Email,
				Phone:       user.Spec.Phone,
				Avatar:      user.Spec.Avatar,
				Bio:         user.Spec.Bio,
				Disabled:    user.Spec.Disabled,
				CreatedAt:   user.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportPosts(ctx context.Context) ([]models.PostBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]models.PostBackup, 0, len(exts))
	for _, ext := range exts {
		if post, ok := ext.(*content.Post); ok {
			var excerpt string
			if !post.Spec.Excerpt.AutoGenerate {
				excerpt = post.Spec.Excerpt.Raw
			}
			backups = append(backups, models.PostBackup{
				Name:            post.Metadata.Name,
				Title:           post.Spec.Title,
				Slug:            post.Spec.Slug,
				ReleaseSnapshot: post.Spec.ReleaseSnapshot,
				HeadSnapshot:     post.Spec.HeadSnapshot,
				Owner:           post.Spec.Owner,
				Cover:           post.Spec.Cover,
				Publish:         post.Spec.Publish,
				Pinned:          post.Spec.Pinned,
				AllowComment:    post.Spec.AllowComment,
				Visible:         string(post.Spec.Visible),
				Excerpt:         excerpt,
				Categories:      post.Spec.Categories,
				Tags:            post.Spec.Tags,
				CreatedAt:       post.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportPages(ctx context.Context) ([]models.PageBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]models.PageBackup, 0, len(exts))
	for _, ext := range exts {
		if page, ok := ext.(*content.SinglePage); ok {
			var excerpt string
			if !page.Spec.Excerpt.AutoGenerate {
				excerpt = page.Spec.Excerpt.Raw
			}
			backups = append(backups, models.PageBackup{
				Name:            page.Metadata.Name,
				Title:           page.Spec.Title,
				Slug:            page.Spec.Slug,
				ReleaseSnapshot: page.Spec.ReleaseSnapshot,
				HeadSnapshot:     page.Spec.HeadSnapshot,
				Owner:           page.Spec.Owner,
				Cover:           page.Spec.Cover,
				Publish:         page.Spec.Publish,
				Pinned:          page.Spec.Pinned,
				AllowComment:    page.Spec.AllowComment,
				Visible:         string(page.Spec.Visible),
				Excerpt:         excerpt,
				CreatedAt:       page.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportCategories(ctx context.Context) ([]models.CategoryBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]models.CategoryBackup, 0, len(exts))
	for _, ext := range exts {
		if cat, ok := ext.(*content.Category); ok {
			backups = append(backups, models.CategoryBackup{
				Name:        cat.Metadata.Name,
				DisplayName: cat.Spec.DisplayName,
				Slug:        cat.Spec.Slug,
				Description: cat.Spec.Description,
				Cover:       cat.Spec.Cover,
				Priority:    cat.Spec.Priority,
				ParentName:  cat.Spec.ParentName,
				Children:    cat.Spec.Children,
				CreatedAt:   cat.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportTags(ctx context.Context) ([]models.TagBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]models.TagBackup, 0, len(exts))
	for _, ext := range exts {
		if tag, ok := ext.(*content.Tag); ok {
			backups = append(backups, models.TagBackup{
				Name:        tag.Metadata.Name,
				DisplayName: tag.Spec.DisplayName,
				Slug:        tag.Spec.Slug,
				Color:       tag.Spec.Color,
				Cover:       tag.Spec.Cover,
				CreatedAt:   tag.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) exportMenus(ctx context.Context) ([]models.MenuBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   core.MenuGroup,
		Version: core.MenuVersion,
		Kind:    core.MenuKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]models.MenuBackup, 0, len(exts))
	for _, ext := range exts {
		if menu, ok := ext.(*core.Menu); ok {
			items := s.convertMenuItems(menu.Spec.MenuItems)
			backups = append(backups, models.MenuBackup{
				Name:        menu.Metadata.Name,
				DisplayName: menu.Spec.DisplayName,
				Items:       items,
				CreatedAt:   menu.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}

func (s *BackupService) convertMenuItems(items []core.MenuItem) []models.MenuItemBackup {
	if len(items) == 0 {
		return nil
	}
	backups := make([]models.MenuItemBackup, len(items))
	for i, item := range items {
		backups[i] = models.MenuItemBackup{
			Name:        item.Name,
			DisplayName: item.DisplayName,
			Href:        item.Href,
			Target:      item.Target,
			Priority:    item.Priority,
			Children:    s.convertMenuItems(item.Children),
		}
	}
	return backups
}

func (s *BackupService) exportConfigMaps(ctx context.Context) ([]models.ConfigMapBackup, error) {
	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}
	exts, err := s.client.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, err
	}

	backups := make([]models.ConfigMapBackup, 0, len(exts))
	for _, ext := range exts {
		if cm, ok := ext.(*settings.ConfigMap); ok {
			backups = append(backups, models.ConfigMapBackup{
				Name:      cm.Metadata.Name,
				Data:      cm.Data,
				CreatedAt: cm.Metadata.CreationTimestamp.Format(time.RFC3339),
			})
		}
	}

	return backups, nil
}
