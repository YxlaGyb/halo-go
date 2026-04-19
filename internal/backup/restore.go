package backup

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"gorm.io/gorm"

	"openolah/internal/models"
)

type RestoreService struct {
	db *gorm.DB
}

func NewRestoreService(db *gorm.DB) *RestoreService {
	return &RestoreService{db: db}
}

func (s *RestoreService) RestoreFromFile(filepath string) error {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	var backupData BackupData
	if err := json.Unmarshal(data, &backupData); err != nil {
		return fmt.Errorf("failed to parse backup file: %w", err)
	}

	return s.restoreAll(&backupData)
}

func (s *RestoreService) restoreAll(data *BackupData) error {
	if err := s.restoreUsers(data.Users); err != nil {
		return fmt.Errorf("failed to restore users: %w", err)
	}

	if err := s.restoreCategories(data.Categories); err != nil {
		return fmt.Errorf("failed to restore categories: %w", err)
	}

	if err := s.restoreTags(data.Tags); err != nil {
		return fmt.Errorf("failed to restore tags: %w", err)
	}

	if err := s.restorePosts(data.Posts); err != nil {
		return fmt.Errorf("failed to restore posts: %w", err)
	}

	if err := s.restorePages(data.Pages); err != nil {
		return fmt.Errorf("failed to restore pages: %w", err)
	}

	if err := s.restoreMenus(data.Menus); err != nil {
		return fmt.Errorf("failed to restore menus: %w", err)
	}

	if err := s.restoreSettings(data.Settings); err != nil {
		return fmt.Errorf("failed to restore settings: %w", err)
	}

	return nil
}

func (s *RestoreService) restoreUsers(users []UserBackup) error {
	for _, user := range users {
		var existing models.User
		result := s.db.Where("id = ?", user.ID).First(&existing)

		createdAt, _ := time.Parse(time.RFC3339, user.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, user.UpdatedAt)

		if result.Error == gorm.ErrRecordNotFound {
			newUser := models.User{
				ID:          user.ID,
				Username:    user.Username,
				Email:       user.Email,
				Nickname:    user.Nickname,
				Role:        user.Role,
				Avatar:      user.Avatar,
				Description: user.Description,
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			}
			if err := s.db.Create(&newUser).Error; err != nil {
				return fmt.Errorf("failed to create user %s: %w", user.Username, err)
			}
		} else {
			existing.Username = user.Username
			existing.Email = user.Email
			existing.Nickname = user.Nickname
			existing.Role = user.Role
			existing.Avatar = user.Avatar
			existing.Description = user.Description
			existing.UpdatedAt = updatedAt
			if err := s.db.Save(&existing).Error; err != nil {
				return fmt.Errorf("failed to update user %s: %w", user.Username, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restoreCategories(categories []CategoryBackup) error {
	for _, cat := range categories {
		var existing models.Category
		result := s.db.Where("id = ?", cat.ID).First(&existing)

		createdAt, _ := time.Parse(time.RFC3339, cat.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, cat.UpdatedAt)

		if result.Error == gorm.ErrRecordNotFound {
			newCat := models.Category{
				ID:          cat.ID,
				Name:        cat.Name,
				Slug:        cat.Slug,
				Description: cat.Description,
				ParentID:    cat.ParentID,
				Thumbnail:   cat.Thumbnail,
				Priority:    cat.Priority,
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			}
			if err := s.db.Create(&newCat).Error; err != nil {
				return fmt.Errorf("failed to create category %s: %w", cat.Name, err)
			}
		} else {
			existing.Name = cat.Name
			existing.Slug = cat.Slug
			existing.Description = cat.Description
			existing.ParentID = cat.ParentID
			existing.Thumbnail = cat.Thumbnail
			existing.Priority = cat.Priority
			existing.UpdatedAt = updatedAt
			if err := s.db.Save(&existing).Error; err != nil {
				return fmt.Errorf("failed to update category %s: %w", cat.Name, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restoreTags(tags []TagBackup) error {
	for _, tag := range tags {
		var existing models.Tag
		result := s.db.Where("id = ?", tag.ID).First(&existing)

		createdAt, _ := time.Parse(time.RFC3339, tag.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, tag.UpdatedAt)

		if result.Error == gorm.ErrRecordNotFound {
			newTag := models.Tag{
				ID:        tag.ID,
				Name:      tag.Name,
				Slug:      tag.Slug,
				Color:     tag.Color,
				Thumbnail: tag.Thumbnail,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			}
			if err := s.db.Create(&newTag).Error; err != nil {
				return fmt.Errorf("failed to create tag %s: %w", tag.Name, err)
			}
		} else {
			existing.Name = tag.Name
			existing.Slug = tag.Slug
			existing.Color = tag.Color
			existing.Thumbnail = tag.Thumbnail
			existing.UpdatedAt = updatedAt
			if err := s.db.Save(&existing).Error; err != nil {
				return fmt.Errorf("failed to update tag %s: %w", tag.Name, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restorePosts(posts []PostBackup) error {
	for _, post := range posts {
		var existing models.Post
		result := s.db.Where("id = ?", post.ID).First(&existing)

		createdAt, _ := time.Parse(time.RFC3339, post.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, post.UpdatedAt)

		if result.Error == gorm.ErrRecordNotFound {
			newPost := models.Post{
				ID:              post.ID,
				Title:           post.Title,
				Slug:            post.Slug,
				Content:         post.Content,
				Status:          post.Status,
				WordCount:       post.WordCount,
				IsTop:           post.IsTop,
				UserID:          post.UserID,
				Thumbnail:       post.Thumbnail,
				Summary:         post.Summary,
				Visits:          post.Visits,
				CreatedAt:       createdAt,
				UpdatedAt:       updatedAt,
			}
			if err := s.db.Create(&newPost).Error; err != nil {
				return fmt.Errorf("failed to create post %s: %w", post.Title, err)
			}
			s.restorePostRelations(newPost.ID, post.CategoryIDs, post.TagIDs)
		} else {
			existing.Title = post.Title
			existing.Slug = post.Slug
			existing.Content = post.Content
			existing.Status = post.Status
			existing.WordCount = post.WordCount
			existing.IsTop = post.IsTop
			existing.UserID = post.UserID
			existing.Thumbnail = post.Thumbnail
			existing.Summary = post.Summary
			existing.Visits = post.Visits
			existing.UpdatedAt = updatedAt
			if err := s.db.Save(&existing).Error; err != nil {
				return fmt.Errorf("failed to update post %s: %w", post.Title, err)
			}
			s.restorePostRelations(existing.ID, post.CategoryIDs, post.TagIDs)
		}
	}
	return nil
}

func (s *RestoreService) restorePostRelations(postID uint, categoryIDs, tagIDs []uint) {
	s.db.Where("post_id = ?", postID).Delete(&models.PostCategory{})
	s.db.Where("post_id = ?", postID).Delete(&models.PostTag{})

	for _, catID := range categoryIDs {
		s.db.Create(&models.PostCategory{PostID: postID, CategoryID: catID})
	}

	for _, tagID := range tagIDs {
		s.db.Create(&models.PostTag{PostID: postID, TagID: tagID})
	}
}

func (s *RestoreService) restorePages(pages []PageBackup) error {
	for _, page := range pages {
		var existing models.Page
		result := s.db.Where("id = ?", page.ID).First(&existing)

		createdAt, _ := time.Parse(time.RFC3339, page.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, page.UpdatedAt)

		if result.Error == gorm.ErrRecordNotFound {
			newPage := models.Page{
				ID:        page.ID,
				Title:     page.Title,
				Slug:      page.Slug,
				Content:   page.Content,
				Status:    page.Status,
				UserID:    page.UserID,
				Thumbnail: page.Thumbnail,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			}
			if err := s.db.Create(&newPage).Error; err != nil {
				return fmt.Errorf("failed to create page %s: %w", page.Title, err)
			}
		} else {
			existing.Title = page.Title
			existing.Slug = page.Slug
			existing.Content = page.Content
			existing.Status = page.Status
			existing.UserID = page.UserID
			existing.Thumbnail = page.Thumbnail
			existing.UpdatedAt = updatedAt
			if err := s.db.Save(&existing).Error; err != nil {
				return fmt.Errorf("failed to update page %s: %w", page.Title, err)
			}
		}
	}
	return nil
}

func (s *RestoreService) restoreMenus(menus []MenuBackup) error {
	menuIDMap := make(map[uint]uint)

	for _, menu := range menus {
		var existing models.Menu
		result := s.db.Where("id = ?", menu.ID).First(&existing)

		createdAt, _ := time.Parse(time.RFC3339, menu.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, menu.UpdatedAt)

		var newMenuID uint
		if result.Error == gorm.ErrRecordNotFound {
			newMenu := models.Menu{
				ID:        menu.ID,
				Name:      menu.Name,
				Slug:      menu.Slug,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			}
			if err := s.db.Create(&newMenu).Error; err != nil {
				return fmt.Errorf("failed to create menu %s: %w", menu.Name, err)
			}
			newMenuID = newMenu.ID
		} else {
			existing.Name = menu.Name
			existing.Slug = menu.Slug
			existing.UpdatedAt = updatedAt
			if err := s.db.Save(&existing).Error; err != nil {
				return fmt.Errorf("failed to update menu %s: %w", menu.Name, err)
			}
			newMenuID = existing.ID
		}
		menuIDMap[menu.ID] = newMenuID
	}

	for _, menu := range menus {
		newMenuID := menuIDMap[menu.ID]
		s.db.Where("menu_id = ?", newMenuID).Delete(&models.MenuItem{})

		itemIDMap := make(map[uint]uint)
		for _, item := range menu.Items {
			createdAt, _ := time.Parse(time.RFC3339, item.CreatedAt)
			updatedAt, _ := time.Parse(time.RFC3339, item.UpdatedAt)

			var targetRef *models.TargetRef
			if item.TargetRef != nil {
				ref := models.TargetRef{
					Kind: models.TargetRefKind(item.TargetRef.Kind),
					Name: item.TargetRef.Name,
				}
				targetRef = &ref
			}

			newItem := models.MenuItem{
				ID:        item.ID,
				MenuID:    newMenuID,
				Name:      item.Name,
				URL:       item.URL,
				Priority:  item.Priority,
				TargetRef: targetRef,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			}
			if err := s.db.Create(&newItem).Error; err != nil {
				return fmt.Errorf("failed to create menu item %s: %w", item.Name, err)
			}
			itemIDMap[item.ID] = newItem.ID
		}

		for _, item := range menu.Items {
			if item.ParentID != nil {
				newItemID := itemIDMap[item.ID]
				newParentID := itemIDMap[*item.ParentID]
				s.db.Model(&models.MenuItem{}).Where("id = ?", newItemID).Update("parent_id", newParentID)
			}
		}
	}

	return nil
}

func (s *RestoreService) restoreSettings(settings []SettingBackup) error {
	for _, setting := range settings {
		var existing models.Setting
		result := s.db.Where("`key` = ?", setting.Key).First(&existing)

		createdAt, _ := time.Parse(time.RFC3339, setting.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, setting.UpdatedAt)

		if result.Error == gorm.ErrRecordNotFound {
			newSetting := models.Setting{
				Key:       setting.Key,
				Value:     setting.Value,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			}
			if err := s.db.Create(&newSetting).Error; err != nil {
				return fmt.Errorf("failed to create setting %s: %w", setting.Key, err)
			}
		} else {
			existing.Value = setting.Value
			existing.UpdatedAt = updatedAt
			if err := s.db.Save(&existing).Error; err != nil {
				return fmt.Errorf("failed to update setting %s: %w", setting.Key, err)
			}
		}
	}
	return nil
}
