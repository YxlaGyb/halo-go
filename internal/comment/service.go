package comment

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"openolah/internal/models"
	"openolah/internal/queue"
)

type CommentService struct {
	db           *gorm.DB
	queue        queue.Queue
	notifier     CommentNotifier
	autoModerate bool
}

func NewCommentService(db *gorm.DB, q queue.Queue, notifier CommentNotifier) *CommentService {
	return &CommentService{
		db:           db,
		queue:        q,
		notifier:     notifier,
		autoModerate: false,
	}
}

func (s *CommentService) SetAutoModerate(enabled bool) {
	s.autoModerate = enabled
}

func (s *CommentService) CreateComment(ctx context.Context, comment *models.Comment) error {
	if s.autoModerate {
		comment.Status = models.CommentStatusApproved
	} else {
		comment.Status = models.CommentStatusPending
	}

	if err := s.db.WithContext(ctx).Create(comment).Error; err != nil {
		return fmt.Errorf("failed to create comment: %w", err)
	}

	s.sendNotificationAsync(ctx, comment, "new_comment")

	return nil
}

func (s *CommentService) GetComment(ctx context.Context, id uint) (*models.Comment, error) {
	var comment models.Comment
	if err := s.db.WithContext(ctx).First(&comment, id).Error; err != nil {
		return nil, fmt.Errorf("comment not found: %w", err)
	}
	return &comment, nil
}

func (s *CommentService) GetCommentsByPost(ctx context.Context, postID uint, status *models.CommentStatus, page, pageSize int) ([]models.Comment, int64, error) {
	var comments []models.Comment
	var total int64

	query := s.db.WithContext(ctx).Model(&models.Comment{}).Where("post_id = ?", postID)

	if status != nil {
		query = query.Where("status = ?", *status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count comments: %w", err)
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&comments).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get comments: %w", err)
	}

	return comments, total, nil
}

func (s *CommentService) UpdateComment(ctx context.Context, comment *models.Comment) error {
	if err := s.db.WithContext(ctx).Save(comment).Error; err != nil {
		return fmt.Errorf("failed to update comment: %w", err)
	}
	return nil
}

func (s *CommentService) DeleteComment(ctx context.Context, id uint) error {
	if err := s.db.WithContext(ctx).Delete(&models.Comment{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}
	return nil
}

func (s *CommentService) ApproveComment(ctx context.Context, id uint) error {
	return s.UpdateCommentStatus(ctx, id, models.CommentStatusApproved)
}

func (s *CommentService) RejectComment(ctx context.Context, id uint) error {
	return s.UpdateCommentStatus(ctx, id, models.CommentStatusRejected)
}

func (s *CommentService) MarkAsSpam(ctx context.Context, id uint) error {
	return s.UpdateCommentStatus(ctx, id, models.CommentStatusSpam)
}

func (s *CommentService) UpdateCommentStatus(ctx context.Context, id uint, status models.CommentStatus) error {
	result := s.db.WithContext(ctx).Model(&models.Comment{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return fmt.Errorf("failed to update comment status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("comment not found")
	}
	return nil
}

func (s *CommentService) CreateReply(ctx context.Context, reply *models.Reply) error {
	var comment models.Comment
	if err := s.db.WithContext(ctx).First(&comment, reply.CommentID).Error; err != nil {
		return fmt.Errorf("parent comment not found: %w", err)
	}

	reply.Status = models.CommentStatusApproved

	if err := s.db.WithContext(ctx).Create(reply).Error; err != nil {
		return fmt.Errorf("failed to create reply: %w", err)
	}

	s.sendReplyNotificationAsync(ctx, reply, &comment)

	return nil
}

func (s *CommentService) GetReplies(ctx context.Context, commentID uint) ([]models.Reply, error) {
	var replies []models.Reply
	if err := s.db.WithContext(ctx).Where("comment_id = ? AND status = ?", commentID, models.CommentStatusApproved).Order("created_at ASC").Find(&replies).Error; err != nil {
		return nil, fmt.Errorf("failed to get replies: %w", err)
	}
	return replies, nil
}

func (s *CommentService) PendingCount(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.Comment{}).Where("status = ?", models.CommentStatusPending).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count pending comments: %w", err)
	}
	return count, nil
}

func (s *CommentService) sendNotificationAsync(ctx context.Context, comment *models.Comment, notificationType string) {
	if s.notifier == nil || s.queue == nil {
		return
	}

	payload := map[string]interface{}{
		"type":    notificationType,
		"comment": comment,
	}

	task := queue.NewTask("", "comment_notification", payload, 3)
	if err := s.queue.Enqueue(ctx, task); err != nil {
		fmt.Printf("failed to enqueue comment notification: %v\n", err)
	}
}

func (s *CommentService) sendReplyNotificationAsync(ctx context.Context, reply *models.Reply, comment *models.Comment) {
	if s.notifier == nil || s.queue == nil {
		return
	}

	payload := map[string]interface{}{
		"type":    "new_reply",
		"reply":   reply,
		"comment": comment,
	}

	task := queue.NewTask("", "reply_notification", payload, 3)
	if err := s.queue.Enqueue(ctx, task); err != nil {
		fmt.Printf("failed to enqueue reply notification: %v\n", err)
	}
}
