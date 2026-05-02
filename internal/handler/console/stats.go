package console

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
	if statsService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stats service not initialized"})
		return
	}
	statsData, err := statsService.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, statsData)
}

func GetDashboardStats(c *gin.Context) {
	if statsService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stats service not initialized"})
		return
	}
	statsData, err := statsService.GetDashboardStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, statsData)
}

func GetPostStats(c *gin.Context) {
	if statsService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stats service not initialized"})
		return
	}
	statsData, err := statsService.GetPostStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, statsData)
}

func GetCommentStats(c *gin.Context) {
	if statsService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stats service not initialized"})
		return
	}
	statsData, err := statsService.GetCommentStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, statsData)
}

func GetUserStats(c *gin.Context) {
	if statsService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stats service not initialized"})
		return
	}
	statsData, err := statsService.GetUserStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, statsData)
}

func GetVisitStats(c *gin.Context) {
	if statsService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stats service not initialized"})
		return
	}
	statsData, err := statsService.GetVisitStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, statsData)
}

func GetRecentPosts(c *gin.Context) {
	if statsService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stats service not initialized"})
		return
	}
	posts, err := statsService.GetRecentPosts(c.Request.Context(), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": posts})
}

func GetPendingComments(c *gin.Context) {
	if statsService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stats service not initialized"})
		return
	}
	comments, err := statsService.GetPendingComments(c.Request.Context(), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": comments})
}
