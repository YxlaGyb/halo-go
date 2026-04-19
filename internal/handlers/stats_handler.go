package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/stats"
)

var statsService *stats.StatsService

func SetStatsService(s *stats.StatsService) {
	statsService = s
}

func GetStats(c *gin.Context) {
	stats, err := statsService.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func GetDashboardStats(c *gin.Context) {
	stats, err := statsService.GetDashboardStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func GetPostStats(c *gin.Context) {
	stats, err := statsService.GetPostStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func GetCommentStats(c *gin.Context) {
	stats, err := statsService.GetCommentStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func GetUserStats(c *gin.Context) {
	stats, err := statsService.GetUserStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func GetVisitStats(c *gin.Context) {
	stats, err := statsService.GetVisitStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func GetRecentPosts(c *gin.Context) {
	posts, err := statsService.GetRecentPosts(c.Request.Context(), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": posts})
}

func GetPendingComments(c *gin.Context) {
	comments, err := statsService.GetPendingComments(c.Request.Context(), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": comments})
}
