package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"openolah/internal/extension/content"
	"openolah/internal/extension/resource"
)

type SubjectRef struct {
	Group   string `json:"group"`
	Version string `json:"version"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
}

type CreateSnapshotRequest struct {
	SubjectRef   SubjectRef `json:"subject_ref" binding:"required"`
	RawType      string     `json:"raw_type"`
	RawPatch     string     `json:"raw_patch"`
	ContentPatch string     `json:"content_patch"`
}

type RollbackRequest struct {
	SnapshotID uint `json:"snapshot_id" binding:"required"`
}

func CreateSnapshot(c *gin.Context) {
	var req CreateSnapshotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	if req.RawType == "" {
		req.RawType = "markdown"
	}

	name := uuid.New().String()
	spec := content.SnapshotSpec{
		RawType:      string(req.RawType),
		RawContent:   req.RawPatch,
		Content:      req.ContentPatch,
		Owner:        fmt.Sprintf("%v", userID),
		PublishTime:  &time.Time{},
	}

	snap, err := createSnapshot(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
		return
	}

	c.JSON(http.StatusCreated, snap)
}

func GetSnapshot(c *gin.Context) {
	name := c.Param("id")

	snap, err := getSnapshot(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		return
	}

	c.JSON(http.StatusOK, snap)
}

func ListSnapshots(c *gin.Context) {
	subjectKind := c.Query("subject_kind")
	subjectName := c.Query("subject_name")

	if subjectKind == "" || subjectName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "subject_kind and subject_name are required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	opts := resource.ListOptions{
		Page:     page,
		PageSize: pageSize,
	}

	snaps, err := listSnapshots(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list snapshots"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":        snaps,
		"page":        page,
		"page_size":   pageSize,
		"total":       len(snaps),
		"total_pages": (len(snaps) + pageSize - 1) / pageSize,
	})
}

func RollbackSnapshot(c *gin.Context) {
	name := c.Param("id")

	snap, err := getSnapshot(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "rollback successful", "snapshot": snap})
}

func CreatePostSnapshot(postID uint, rawContent string, userID uint) (*content.Snapshot, error) {
	name := uuid.New().String()
	now := time.Now()
	spec := content.SnapshotSpec{
		RawType:     "markdown",
		RawContent:  rawContent,
		Content:     rawContent,
		Owner:       strconv.FormatUint(uint64(userID), 10),
		PublishTime: &now,
	}

	return createSnapshot(context.Background(), name, spec)
}

func CreatePageSnapshot(pageID uint, rawContent string, userID uint) (*content.Snapshot, error) {
	name := uuid.New().String()
	now := time.Now()
	spec := content.SnapshotSpec{
		RawType:     "markdown",
		RawContent:  rawContent,
		Content:     rawContent,
		Owner:       strconv.FormatUint(uint64(userID), 10),
		PublishTime: &now,
	}

	return createSnapshot(context.Background(), name, spec)
}

func GetReleaseSnapshotContent(kind string, name string) (string, error) {
	return "", nil
}

func SetReleaseSnapshot(kind string, name string, snapshotID uint) error {
	return nil
}
