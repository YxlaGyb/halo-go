package stats

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"openolah/internal/comment"
	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
)

type StatsService struct {
	db        *gorm.DB
	extClient resource.ExtensionClient
}

func NewStatsService(db *gorm.DB, extClient resource.ExtensionClient) *StatsService {
	return &StatsService{
		db:        db,
		extClient: extClient,
	}
}

type PostStats struct {
	Total     int64 `json:"total"`
	Published int64 `json:"published"`
	Draft     int64 `json:"draft"`
}

func (s *StatsService) GetPostStats(ctx context.Context) (*PostStats, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	exts, err := s.extClient.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}

	var total, published, draft int64
	for _, ext := range exts {
		post, ok := ext.(*content.Post)
		if !ok {
			continue
		}

		if post.IsDeleted() {
			continue
		}

		total++

		if post.IsPublished() {
			published++
		} else {
			draft++
		}
	}

	return &PostStats{
		Total:     total,
		Published: published,
		Draft:     draft,
	}, nil
}

type CommentStats struct {
	Total    int64 `json:"total"`
	Pending  int64 `json:"pending"`
	Approved int64 `json:"approved"`
	Rejected int64 `json:"rejected"`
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
	gvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}

	exts, err := s.extClient.List(ctx, gvk, resource.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return &UserStats{Total: int64(len(exts))}, nil
}

type VisitStats struct {
	TotalVisits   int64   `json:"total_visits"`
	TodayVisits   int64   `json:"today_visits"`
	WeekVisits    int64   `json:"week_visits"`
	MonthVisits   int64   `json:"month_visits"`
	AveragePerDay float64 `json:"average_per_day"`
}

func (s *StatsService) GetVisitStats(ctx context.Context) (*VisitStats, error) {
	postGvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	postExts, err := s.extClient.List(ctx, postGvk, resource.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}

	var totalVisits int64
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekAgo := today.AddDate(0, 0, -7)
	monthAgo := today.AddDate(0, -1, 0)

	var todayVisits, weekVisits, monthVisits int64

	for _, ext := range postExts {
		post, ok := ext.(*content.Post)
		if !ok {
			continue
		}
		if post.IsDeleted() {
			continue
		}

		// Get counter for this post
		counter := core.NewCounter(post.Metadata.Name)
		if err := s.extClient.Get(ctx, post.Metadata.Name, counter); err == nil {
			totalVisits += counter.Spec.Visit
		}

		// Calculate time-based stats based on post creation
		createdAt := post.Metadata.GetCreationTimestamp()
		if createdAt.After(today) || createdAt.Equal(today) {
			todayVisits++
		}
		if createdAt.After(weekAgo) || createdAt.Equal(weekAgo) {
			weekVisits++
		}
		if createdAt.After(monthAgo) || createdAt.Equal(monthAgo) {
			monthVisits++
		}
	}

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
	Visits   VisitStats   `json:"visits"`
}

type SimpleDashboardStats struct {
	Visits           int64 `json:"visits"`
	Comments         int64 `json:"comments"`
	ApprovedComments int64 `json:"approvedComments"`
	Upvotes          int64 `json:"upvotes"`
	Users            int64 `json:"users"`
	Posts            int64 `json:"posts"`
}

func (s *StatsService) GetStats(ctx context.Context) (*SimpleDashboardStats, error) {
	postGvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	userGvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}

	var visits, comments, approvedComments, upvotes int64

	postExts, err := s.extClient.List(ctx, postGvk, resource.ListOptions{})
	if err == nil {
		for _, ext := range postExts {
			post, ok := ext.(*content.Post)
			if !ok {
				continue
			}
			if post.IsDeleted() {
				continue
			}
			counter := core.NewCounter(post.Metadata.Name)
			if err := s.extClient.Get(ctx, post.Metadata.Name, counter); err == nil {
				visits += counter.Spec.Visit
				upvotes += counter.Spec.Upvote
			}
		}
	}

	if err := s.db.WithContext(ctx).Model(&comment.Comment{}).Count(&comments).Error; err != nil {
		comments = 0
	}

	if err := s.db.WithContext(ctx).Model(&comment.Comment{}).Where("status = ?", comment.CommentStatusApproved).Count(&approvedComments).Error; err != nil {
		approvedComments = 0
	}

	var users, posts int64

	userExts, err := s.extClient.List(ctx, userGvk, resource.ListOptions{})
	if err == nil {
		users = int64(len(userExts))
	}

	for _, ext := range postExts {
		post, ok := ext.(*content.Post)
		if !ok {
			continue
		}
		if post.IsDeleted() {
			continue
		}
		if post.IsPublished() {
			posts++
		}
	}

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

	gvk := resource.GroupVersionKind{
		Group:   content.PostGroup,
		Version: content.PostVersion,
		Kind:    content.PostKind,
	}

	opts := resource.ListOptions{
		Page:     1,
		PageSize: limit,
		SortBy:   "creationTimestamp",
		SortDesc: true,
	}

	exts, err := s.extClient.List(ctx, gvk, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}

	result := make([]RecentPost, 0, len(exts))
	for _, ext := range exts {
		post, ok := ext.(*content.Post)
		if !ok {
			continue
		}

		status := "DRAFT"
		if post.IsPublished() {
			status = "PUBLISHED"
		}

		result = append(result, RecentPost{
			Title:     post.Spec.Title,
			Status:    status,
			CreatedAt: post.Metadata.GetCreationTimestamp(),
			UpdatedAt: post.Metadata.GetCreationTimestamp(),
		})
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
