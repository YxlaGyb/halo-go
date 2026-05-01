package comment

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"openolah/internal/models"
)

type CommentModerator struct {
	db *gorm.DB
}

func NewCommentModerator(db *gorm.DB) *CommentModerator {
	return &CommentModerator{db: db}
}

func (m *CommentModerator) Moderate(ctx context.Context, comment *models.Comment) models.CommentStatus {
	keywords := []string{"spam", "buy now", "free money", "click here"}
	content := comment.Content

	for _, keyword := range keywords {
		if len(content) >= len(keyword) {
			for i := 0; i <= len(content)-len(keyword); i++ {
				if content[i:i+len(keyword)] == keyword {
					return models.CommentStatusSpam
				}
			}
		}
	}

	return models.CommentStatusPending
}

func (m *CommentModerator) AutoModerateBatch(ctx context.Context) (int, error) {
	var pendingComments []models.Comment
	if err := m.db.WithContext(ctx).Where("status = ?", models.CommentStatusPending).Find(&pendingComments).Error; err != nil {
		return 0, fmt.Errorf("failed to get pending comments: %w", err)
	}

	approved := 0
	for _, comment := range pendingComments {
		status := m.Moderate(ctx, &comment)
		if err := m.db.WithContext(ctx).Model(&comment).Update("status", status).Error; err != nil {
			continue
		}
		if status == models.CommentStatusApproved {
			approved++
		}
	}

	return approved, nil
}
