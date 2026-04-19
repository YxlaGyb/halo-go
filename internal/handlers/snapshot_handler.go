package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/models"
	"openolah/internal/snapshot"
)

type CreateSnapshotRequest struct {
	SubjectRef    snapshot.SubjectRef `json:"subject_ref" binding:"required"`
	RawType       snapshot.RawType    `json:"raw_type"`
	RawPatch      string              `json:"raw_patch"`
	ContentPatch  string              `json:"content_patch"`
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
		req.RawType = snapshot.RawTypeMarkdown
	}

	snap := snapshot.Snapshot{
		SubjectRef:    req.SubjectRef,
		RawType:       req.RawType,
		RawPatch:      req.RawPatch,
		ContentPatch:  req.ContentPatch,
		Owner:         userID.(uint),
		LastModifyTime: time.Now(),
	}

	if err := db.Create(&snap).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create snapshot"})
		return
	}

	c.JSON(http.StatusCreated, snap)
}

func GetSnapshot(c *gin.Context) {
	id := c.Param("id")

	var snap snapshot.Snapshot
	if err := db.First(&snap, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get snapshot"})
		}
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

	offset := (page - 1) * pageSize

	var snaps []snapshot.Snapshot
	var total int64

	query := db.Model(&snapshot.Snapshot{}).
		Where("subject_kind = ? AND subject_name = ?", subjectKind, subjectName)

	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count snapshots"})
		return
	}

	if err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&snaps).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list snapshots"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":        snaps,
		"page":        page,
		"page_size":   pageSize,
		"total":       total,
		"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

func RollbackSnapshot(c *gin.Context) {
	id := c.Param("id")

	var snap snapshot.Snapshot
	if err := db.First(&snap, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get snapshot"})
		}
		return
	}

	var err error
	switch snap.SubjectRef.Kind {
	case "Post":
		err = rollbackPost(snap)
	case "Page":
		err = rollbackPage(snap)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported subject kind"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to rollback: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "rollback successful"})
}

func rollbackPost(snap snapshot.Snapshot) error {
	postID, err := strconv.ParseUint(snap.SubjectRef.Name, 10, 32)
	if err != nil {
		return err
	}

	var post models.Post
	if err := db.First(&post, postID).Error; err != nil {
		return err
	}

	if snap.RawPatch != "" {
		post.Content = snap.RawPatch
	}

	if err := db.Save(&post).Error; err != nil {
		return err
	}

	return nil
}

func rollbackPage(snap snapshot.Snapshot) error {
	pageID, err := strconv.ParseUint(snap.SubjectRef.Name, 10, 32)
	if err != nil {
		return err
	}

	var page models.Page
	if err := db.First(&page, pageID).Error; err != nil {
		return err
	}

	if snap.RawPatch != "" {
		page.Content = snap.RawPatch
	}

	if err := db.Save(&page).Error; err != nil {
		return err
	}

	return nil
}

func CreatePostSnapshot(postID uint, content string, userID uint) (*snapshot.Snapshot, error) {
	snap := snapshot.Snapshot{
		SubjectRef: snapshot.SubjectRef{
			Group:    "",
			Version:  "v1",
			Kind:     "Post",
			Name:     strconv.FormatUint(uint64(postID), 10),
		},
		RawType:       snapshot.RawTypeMarkdown,
		RawPatch:      content,
		ContentPatch:  content,
		Owner:         userID,
		LastModifyTime: time.Now(),
	}

	if err := db.Create(&snap).Error; err != nil {
		return nil, err
	}

	return &snap, nil
}

func CreatePageSnapshot(pageID uint, content string, userID uint) (*snapshot.Snapshot, error) {
	snap := snapshot.Snapshot{
		SubjectRef: snapshot.SubjectRef{
			Group:    "",
			Version:  "v1",
			Kind:     "Page",
			Name:     strconv.FormatUint(uint64(pageID), 10),
		},
		RawType:       snapshot.RawTypeMarkdown,
		RawPatch:      content,
		ContentPatch:  content,
		Owner:         userID,
		LastModifyTime: time.Now(),
	}

	if err := db.Create(&snap).Error; err != nil {
		return nil, err
	}

	return &snap, nil
}

func GetReleaseSnapshotContent(kind string, name string) (string, error) {
	var post models.Post
	var page models.Page
	var releaseSnapshotID *uint

	if kind == "Post" {
		postID, err := strconv.ParseUint(name, 10, 32)
		if err != nil {
			return "", err
		}
		if err := db.First(&post, postID).Error; err != nil {
			return "", err
		}
		releaseSnapshotID = post.ReleaseSnapshotID
	} else if kind == "Page" {
		pageID, err := strconv.ParseUint(name, 10, 32)
		if err != nil {
			return "", err
		}
		if err := db.First(&page, pageID).Error; err != nil {
			return "", err
		}
		releaseSnapshotID = page.ReleaseSnapshotID
	} else {
		return "", nil
	}

	if releaseSnapshotID == nil {
		if kind == "Post" {
			return post.Content, nil
		}
		return page.Content, nil
	}

	var snap snapshot.Snapshot
	if err := db.First(&snap, *releaseSnapshotID).Error; err != nil {
		if kind == "Post" {
			return post.Content, nil
		}
		return page.Content, nil
	}

	return snap.RawPatch, nil
}

func SetReleaseSnapshot(kind string, name string, snapshotID uint) error {
	if kind == "Post" {
		id, err := strconv.ParseUint(name, 10, 32)
		if err != nil {
			return err
		}
		return db.Model(&models.Post{}).Where("id = ?", id).Update("release_snapshot_id", snapshotID).Error
	} else if kind == "Page" {
		id, err := strconv.ParseUint(name, 10, 32)
		if err != nil {
			return err
		}
		return db.Model(&models.Page{}).Where("id = ?", id).Update("release_snapshot_id", snapshotID).Error
	}
	return nil
}
