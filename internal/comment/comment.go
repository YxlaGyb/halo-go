package comment

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"openolah/internal/queue"
)

type CommentStatus string

const (
	CommentStatusPending  CommentStatus = "PENDING"
	CommentStatusApproved CommentStatus = "APPROVED"
	CommentStatusRejected CommentStatus = "REJECTED"
	CommentStatusSpam     CommentStatus = "SPAM"
)

type Comment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	PostID    uint           `gorm:"index" json:"post_id"`
	ParentID  *uint          `gorm:"index" json:"parent_id"`
	UserID    uint           `json:"user_id"`
	Author    string         `gorm:"size:50" json:"author"`
	Email     string         `gorm:"size:128" json:"email"`
	Content   string         `gorm:"type:text" json:"content"`
	Status    CommentStatus  `gorm:"size:50;default:'PENDING'" json:"status"`
	IP        string         `gorm:"size:45" json:"ip"`
	UserAgent string         `gorm:"size:500" json:"user_agent"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Comment) TableName() string {
	return "comments"
}

type Reply struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CommentID uint           `gorm:"index" json:"comment_id"`
	UserID    uint           `json:"user_id"`
	Author    string         `gorm:"size:50" json:"author"`
	Email     string         `gorm:"size:128" json:"email"`
	Content   string         `gorm:"type:text" json:"content"`
	Status    CommentStatus  `gorm:"size:50;default:'PENDING'" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Reply) TableName() string {
	return "comment_replies"
}

type CommentService struct {
	db           *gorm.DB
	queue        queue.Queue
	notifier     CommentNotifier
	autoModerate bool
}

type CommentNotifier interface {
	NotifyNewComment(ctx context.Context, comment *Comment, postTitle string) error
	NotifyNewReply(ctx context.Context, reply *Reply, comment *Comment) error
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

func (s *CommentService) CreateComment(ctx context.Context, comment *Comment) error {
	if s.autoModerate {
		comment.Status = CommentStatusApproved
	} else {
		comment.Status = CommentStatusPending
	}

	if err := s.db.WithContext(ctx).Create(comment).Error; err != nil {
		return fmt.Errorf("failed to create comment: %w", err)
	}

	s.sendNotificationAsync(ctx, comment, "new_comment")

	return nil
}

func (s *CommentService) GetComment(ctx context.Context, id uint) (*Comment, error) {
	var comment Comment
	if err := s.db.WithContext(ctx).First(&comment, id).Error; err != nil {
		return nil, fmt.Errorf("comment not found: %w", err)
	}
	return &comment, nil
}

func (s *CommentService) GetCommentsByPost(ctx context.Context, postID uint, status *CommentStatus, page, pageSize int) ([]Comment, int64, error) {
	var comments []Comment
	var total int64

	query := s.db.WithContext(ctx).Model(&Comment{}).Where("post_id = ?", postID)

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

func (s *CommentService) UpdateComment(ctx context.Context, comment *Comment) error {
	if err := s.db.WithContext(ctx).Save(comment).Error; err != nil {
		return fmt.Errorf("failed to update comment: %w", err)
	}
	return nil
}

func (s *CommentService) DeleteComment(ctx context.Context, id uint) error {
	if err := s.db.WithContext(ctx).Delete(&Comment{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}
	return nil
}

func (s *CommentService) ApproveComment(ctx context.Context, id uint) error {
	return s.UpdateCommentStatus(ctx, id, CommentStatusApproved)
}

func (s *CommentService) RejectComment(ctx context.Context, id uint) error {
	return s.UpdateCommentStatus(ctx, id, CommentStatusRejected)
}

func (s *CommentService) MarkAsSpam(ctx context.Context, id uint) error {
	return s.UpdateCommentStatus(ctx, id, CommentStatusSpam)
}

func (s *CommentService) UpdateCommentStatus(ctx context.Context, id uint, status CommentStatus) error {
	result := s.db.WithContext(ctx).Model(&Comment{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return fmt.Errorf("failed to update comment status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("comment not found")
	}
	return nil
}

func (s *CommentService) CreateReply(ctx context.Context, reply *Reply) error {
	var comment Comment
	if err := s.db.WithContext(ctx).First(&comment, reply.CommentID).Error; err != nil {
		return fmt.Errorf("parent comment not found: %w", err)
	}

	reply.Status = CommentStatusApproved

	if err := s.db.WithContext(ctx).Create(reply).Error; err != nil {
		return fmt.Errorf("failed to create reply: %w", err)
	}

	s.sendReplyNotificationAsync(ctx, reply, &comment)

	return nil
}

func (s *CommentService) GetReplies(ctx context.Context, commentID uint) ([]Reply, error) {
	var replies []Reply
	if err := s.db.WithContext(ctx).Where("comment_id = ? AND status = ?", commentID, CommentStatusApproved).Order("created_at ASC").Find(&replies).Error; err != nil {
		return nil, fmt.Errorf("failed to get replies: %w", err)
	}
	return replies, nil
}

func (s *CommentService) PendingCount(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&Comment{}).Where("status = ?", CommentStatusPending).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count pending comments: %w", err)
	}
	return count, nil
}

func (s *CommentService) sendNotificationAsync(ctx context.Context, comment *Comment, notificationType string) {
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

func (s *CommentService) sendReplyNotificationAsync(ctx context.Context, reply *Reply, comment *Comment) {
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

type CommentModerator struct {
	db *gorm.DB
}

func NewCommentModerator(db *gorm.DB) *CommentModerator {
	return &CommentModerator{db: db}
}

func (m *CommentModerator) Moderate(ctx context.Context, comment *Comment) CommentStatus {
	keywords := []string{"spam", "buy now", "free money", "click here"}
	content := comment.Content

	for _, keyword := range keywords {
		if len(content) >= len(keyword) {
			for i := 0; i <= len(content)-len(keyword); i++ {
				if content[i:i+len(keyword)] == keyword {
					return CommentStatusSpam
				}
			}
		}
	}

	return CommentStatusPending
}

func (m *CommentModerator) AutoModerateBatch(ctx context.Context) (int, error) {
	var pendingComments []Comment
	if err := m.db.WithContext(ctx).Where("status = ?", CommentStatusPending).Find(&pendingComments).Error; err != nil {
		return 0, fmt.Errorf("failed to get pending comments: %w", err)
	}

	approved := 0
	for _, comment := range pendingComments {
		status := m.Moderate(ctx, &comment)
		if err := m.db.WithContext(ctx).Model(&comment).Update("status", status).Error; err != nil {
			continue
		}
		if status == CommentStatusApproved {
			approved++
		}
	}

	return approved, nil
}
