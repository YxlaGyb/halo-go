package stats

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"openolah/internal/comment"
	"openolah/internal/models"
)

type StatsService struct {
	db *gorm.DB
}

func NewStatsService(db *gorm.DB) *StatsService {
	return &StatsService{db: db}
}

type PostStats struct {
	Total     int64 `json:"total"`
	Published int64 `json:"published"`
	Draft     int64 `json:"draft"`
}

func (s *StatsService) GetPostStats(ctx context.Context) (*PostStats, error) {
	var total, published, draft int64

	if err := s.db.WithContext(ctx).Model(&models.Post{}).Where("deleted = ?", false).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count posts: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Post{}).Where("status = ? AND deleted = ?", "PUBLISHED", false).Count(&published).Error; err != nil {
		return nil, fmt.Errorf("failed to count published posts: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Post{}).Where("status = ? AND deleted = ?", "DRAFT", false).Count(&draft).Error; err != nil {
		return nil, fmt.Errorf("failed to count draft posts: %w", err)
	}

	return &PostStats{
		Total:     total,
		Published: published,
		Draft:     draft,
	}, nil
}

type CommentStats struct {
	Total       int64 `json:"total"`
	Pending     int64 `json:"pending"`
	Approved    int64 `json:"approved"`
	Rejected    int64 `json:"rejected"`
}

func (s *StatsService) GetCommentStats(ctx context.Context) (*CommentStats, error) {
	var total, pending, approved, rejected int64

	if err := s.db.WithContext(ctx).Model(&comment.Comment{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count comments: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&comment.Comment{}).Where("status = ?", comment.CommentStatusPending).Count(&pending).Error; err != nil {
		return nil, fmt.Errorf("failed to count pending comments: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&comment.Comment{}).Where("status = ?", comment.CommentStatusApproved).Count(&approved).Error; err != nil {
		return nil, fmt.Errorf("failed to count approved comments: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&comment.Comment{}).Where("status = ?", comment.CommentStatusRejected).Count(&rejected).Error; err != nil {
		return nil, fmt.Errorf("failed to count rejected comments: %w", err)
	}

	return &CommentStats{
		Total:    total,
		Pending:  pending,
		Approved: approved,
		Rejected: rejected,
	}, nil
}

type UserStats struct {
	Total int64 `json:"total"`
}

func (s *StatsService) GetUserStats(ctx context.Context) (*UserStats, error) {
	var total int64

	if err := s.db.WithContext(ctx).Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	return &UserStats{Total: total}, nil
}

type VisitStats struct {
	TotalVisits     int64   `json:"total_visits"`
	TodayVisits     int64   `json:"today_visits"`
	WeekVisits      int64   `json:"week_visits"`
	MonthVisits     int64   `json:"month_visits"`
	AveragePerDay   float64 `json:"average_per_day"`
}

func (s *StatsService) GetVisitStats(ctx context.Context) (*VisitStats, error) {
	var totalVisits int64

	if err := s.db.WithContext(ctx).Model(&models.Post{}).Select("COALESCE(SUM(visits), 0)").Scan(&totalVisits).Error; err != nil {
		return nil, fmt.Errorf("failed to get total visits: %w", err)
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekAgo := today.AddDate(0, 0, -7)
	monthAgo := today.AddDate(0, -1, 0)

	var todayVisits, weekVisits, monthVisits int64

	s.db.WithContext(ctx).Model(&models.Post{}).
		Where("updated_at >= ?", today).
		Select("COALESCE(SUM(visits), 0)").
		Scan(&todayVisits)

	s.db.WithContext(ctx).Model(&models.Post{}).
		Where("updated_at >= ?", weekAgo).
		Select("COALESCE(SUM(visits), 0)").
		Scan(&weekVisits)

	s.db.WithContext(ctx).Model(&models.Post{}).
		Where("updated_at >= ?", monthAgo).
		Select("COALESCE(SUM(visits), 0)").
		Scan(&monthVisits)

	daysSinceInstall := now.Sub(time.Date(2024, 1, 1, 0, 0, 0, 0, now.Location())).Hours() / 24
	if daysSinceInstall < 1 {
		daysSinceInstall = 1
	}
	averagePerDay := float64(totalVisits) / daysSinceInstall

	return &VisitStats{
		TotalVisits:   totalVisits,
		TodayVisits:   todayVisits,
		WeekVisits:    weekVisits,
		MonthVisits:   monthVisits,
		AveragePerDay: averagePerDay,
	}, nil
}

type DashboardStats struct {
	Posts    PostStats    `json:"posts"`
	Comments CommentStats `json:"comments"`
	Users    UserStats    `json:"users"`
	Visits   VisitStats  `json:"visits"`
}

type SimpleDashboardStats struct {
	Visits            int64 `json:"visits"`
	Comments          int64 `json:"comments"`
	ApprovedComments  int64 `json:"approvedComments"`
	Upvotes           int64 `json:"upvotes"`
	Users             int64 `json:"users"`
	Posts             int64 `json:"posts"`
}

func (s *StatsService) GetStats(ctx context.Context) (*SimpleDashboardStats, error) {
	var visits, comments, approvedComments, upvotes int64

	if err := s.db.WithContext(ctx).Model(&models.Post{}).Where("deleted = ?", false).Select("COALESCE(SUM(visits), 0)").Scan(&visits).Error; err != nil {
		visits = 0
	}

	if err := s.db.WithContext(ctx).Model(&comment.Comment{}).Count(&comments).Error; err != nil {
		comments = 0
	}

	if err := s.db.WithContext(ctx).Model(&comment.Comment{}).Where("status = ?", comment.CommentStatusApproved).Count(&approvedComments).Error; err != nil {
		approvedComments = 0
	}

	var users, posts int64

	if err := s.db.WithContext(ctx).Model(&models.User{}).Count(&users).Error; err != nil {
		users = 0
	}

	if err := s.db.WithContext(ctx).Model(&models.Post{}).Where("status = ? AND deleted = ?", "PUBLISHED", false).Count(&posts).Error; err != nil {
		posts = 0
	}

	upvotes = 0

	return &SimpleDashboardStats{
		Visits:           visits,
		Comments:         comments,
		ApprovedComments: approvedComments,
		Upvotes:          upvotes,
		Users:            users,
		Posts:            posts,
	}, nil
}

func (s *StatsService) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	posts, err := s.GetPostStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get post stats: %w", err)
	}

	comments, err := s.GetCommentStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get comment stats: %w", err)
	}

	users, err := s.GetUserStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user stats: %w", err)
	}

	visits, err := s.GetVisitStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get visit stats: %w", err)
	}

	return &DashboardStats{
		Posts:    *posts,
		Comments: *comments,
		Users:    *users,
		Visits:   *visits,
	}, nil
}

type RecentPost struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *StatsService) GetRecentPosts(ctx context.Context, limit int) ([]RecentPost, error) {
	if limit <= 0 {
		limit = 10
	}

	var posts []models.Post
	if err := s.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Select("id, title, status, created_at, updated_at").
		Find(&posts).Error; err != nil {
		return nil, fmt.Errorf("failed to get recent posts: %w", err)
	}

	result := make([]RecentPost, len(posts))
	for i, p := range posts {
		result[i] = RecentPost{
			ID:        p.ID,
			Title:     p.Title,
			Status:    p.Status,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		}
	}

	return result, nil
}

type PendingComment struct {
	ID        uint      `json:"id"`
	PostID    uint      `json:"post_id"`
	Author    string    `json:"author"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *StatsService) GetPendingComments(ctx context.Context, limit int) ([]PendingComment, error) {
	if limit <= 0 {
		limit = 10
	}

	var comments []comment.Comment
	if err := s.db.WithContext(ctx).
		Where("status = ?", comment.CommentStatusPending).
		Order("created_at DESC").
		Limit(limit).
		Select("id, post_id, author, content, status, created_at").
		Find(&comments).Error; err != nil {
		return nil, fmt.Errorf("failed to get pending comments: %w", err)
	}

	result := make([]PendingComment, len(comments))
	for i, c := range comments {
		result[i] = PendingComment{
			ID:        c.ID,
			PostID:    c.PostID,
			Author:    c.Author,
			Content:   c.Content,
			Status:    string(c.Status),
			CreatedAt: c.CreatedAt,
		}
	}

	return result, nil
}
