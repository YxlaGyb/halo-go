package comment

import (
	"context"

	"openolah/internal/models"
)

type CommentNotifier interface {
	NotifyNewComment(ctx context.Context, comment *models.Comment, postTitle string) error
	NotifyNewReply(ctx context.Context, reply *models.Reply, comment *models.Comment) error
}
