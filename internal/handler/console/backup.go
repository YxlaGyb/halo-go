package console

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/backup"
	"openolah/internal/extension/migration"
	"openolah/internal/extension/resource"
)

var backupSvcInstance *backup.BackupService
var restoreSvcInstance *backup.RestoreService

func InitBackupServices(db *gorm.DB, client resource.ExtensionClient, workDir string, backupsDir string) {
	backupSvcInstance = backup.NewBackupService(db, client, workDir, backupsDir)
	restoreSvcInstance = backup.NewRestoreService(db, workDir)
	backupSvcInstance.EnsureBackupsDir()
}

type BackupFile struct {
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	ModifiedTime string `json:"modified_time"`
	Phase        string `json:"phase"`
	Filename     string `json:"filename"`
}

func ListBackups(c *gin.Context) {
	if backupSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "backup service not initialized"})
		return
	}

	backups, err := backupSvcInstance.ListBackups(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list backups"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	total := len(backups)
	totalPages := (total + size - 1) / size
	if totalPages == 0 {
		totalPages = 1
	}

	start := (page - 1) * size
	end := start + size
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	pagedItems := backups[start:end]

	items := make([]gin.H, len(pagedItems))
	for i, b := range pagedItems {
		items[i] = gin.H{
			"apiVersion": "migration.halo.run/v1alpha1",
			"kind":       "Backup",
			"metadata": gin.H{
				"name":              b.Metadata.Name,
				"creationTimestamp": b.Metadata.CreationTimestamp,
			},
			"spec": gin.H{
				"format":    b.Spec.Format,
				"expiresAt": b.Spec.ExpiresAt,
			},
			"status": gin.H{
				"phase":               b.Status.Phase,
				"startTimestamp":      b.Status.StartTimestamp,
				"completionTimestamp": b.Status.CompletionTimestamp,
				"filename":            b.Status.Filename,
				"size":                b.Status.Size,
				"failureReason":       b.Status.FailureReason,
				"failureMessage":      b.Status.FailureMessage,
			},
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"page":        page,
		"size":        size,
		"total":       total,
		"totalPages":  totalPages,
		"first":       page == 1,
		"last":        page >= totalPages,
		"hasNext":     page < totalPages,
		"hasPrevious": page > 1,
		"items":       items,
	})
}

func GetBackup(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	if backupSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "backup service not initialized"})
		return
	}

	backupObj, err := backupSvcInstance.GetBackup(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "migration.halo.run/v1alpha1",
		"kind":       "Backup",
		"metadata": gin.H{
			"name":              backupObj.Metadata.Name,
			"creationTimestamp": backupObj.Metadata.CreationTimestamp,
		},
		"spec": gin.H{
			"format":    backupObj.Spec.Format,
			"expiresAt": backupObj.Spec.ExpiresAt,
		},
		"status": gin.H{
			"phase":               backupObj.Status.Phase,
			"startTimestamp":      backupObj.Status.StartTimestamp,
			"completionTimestamp": backupObj.Status.CompletionTimestamp,
			"filename":            backupObj.Status.Filename,
			"size":                backupObj.Status.Size,
			"failureReason":       backupObj.Status.FailureReason,
			"failureMessage":      backupObj.Status.FailureMessage,
		},
	})
}

func CreateBackup(c *gin.Context) {
	if backupSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "backup service not initialized"})
		return
	}

	name := time.Now().Format("20060102-150405")
	backupObj := migration.NewBackup(name)

	if err := backupSvcInstance.CreateBackup(c.Request.Context(), backupObj); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create backup: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"apiVersion": "migration.halo.run/v1alpha1",
		"kind":       "Backup",
		"metadata": gin.H{
			"name":              backupObj.Metadata.Name,
			"creationTimestamp": backupObj.Metadata.CreationTimestamp,
		},
		"spec": gin.H{
			"format":    backupObj.Spec.Format,
			"expiresAt": backupObj.Spec.ExpiresAt,
		},
		"status": gin.H{
			"phase":               backupObj.Status.Phase,
			"startTimestamp":      backupObj.Status.StartTimestamp,
			"completionTimestamp": backupObj.Status.CompletionTimestamp,
			"filename":            backupObj.Status.Filename,
			"size":                backupObj.Status.Size,
			"failureReason":       backupObj.Status.FailureReason,
			"failureMessage":      backupObj.Status.FailureMessage,
		},
	})
}

func DownloadBackup(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	backupObj, err := backupSvcInstance.GetBackup(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup not found"})
		return
	}

	if backupObj.Status.Phase != migration.BackupPhaseSucceeded {
		c.JSON(http.StatusBadRequest, gin.H{"error": "backup is not ready for download"})
		return
	}

	filepath := backupSvcInstance.GetBackupFilePath(backupObj)
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
		return
	}

	c.File(filepath)
}

type RestoreRequest struct {
	Name string `json:"name" binding:"required"`
}

func RestoreBackup(c *gin.Context) {
	if restoreSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "restore service not initialized"})
		return
	}

	var req RestoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	backupObj, err := backupSvcInstance.GetBackup(c.Request.Context(), req.Name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup not found"})
		return
	}

	filepath := backupSvcInstance.GetBackupFilePath(backupObj)
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
		return
	}

	if err := restoreSvcInstance.Restore(c.Request.Context(), filepath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to restore backup: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "backup restored successfully"})
}

func DeleteBackup(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	if err := backupSvcInstance.DeleteBackup(context.Background(), name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete backup: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "backup deleted successfully"})
}

func DownloadBackupByName(c *gin.Context) {
	name := c.Param("name")
	filename := c.Param("filename")
	if name == "" || filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and filename are required"})
		return
	}

	if backupSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "backup service not initialized"})
		return
	}

	backupObj, err := backupSvcInstance.GetBackup(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup not found"})
		return
	}

	if backupObj.Status.Filename != filename {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename mismatch"})
		return
	}

	filepath := backupSvcInstance.GetBackupFilePath(backupObj)
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
		return
	}

	c.FileAttachment(filepath, filename)
}

func RestoreBackupByUpload(c *gin.Context) {
	if restoreSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "restore service not initialized"})
		return
	}

	if backupSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "backup service not initialized"})
		return
	}

	err := c.Request.ParseMultipartForm(32 << 20)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse multipart form: " + err.Error()})
		return
	}

	if file, _, err := c.Request.FormFile("file"); err == nil {
		defer file.Close()
		if err := restoreSvcInstance.RestoreFromUpload(c.Request.Context(), file); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to restore backup: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "backup restored successfully"})
		return
	}

	if filename := c.Request.FormValue("filename"); filename != "" {
		backups, err := backupSvcInstance.ListBackups(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list backups"})
			return
		}
		for _, b := range backups {
			if b.Status.Filename == filename {
				filepath := backupSvcInstance.GetBackupFilePath(b)
				if _, err := os.Stat(filepath); os.IsNotExist(err) {
					c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
					return
				}
				if err := restoreSvcInstance.Restore(c.Request.Context(), filepath); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to restore backup: " + err.Error()})
					return
				}
				c.JSON(http.StatusOK, gin.H{"message": "backup restored successfully"})
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
		return
	}

	if backupName := c.Request.FormValue("backupName"); backupName != "" {
		backupObj, err := backupSvcInstance.GetBackup(c.Request.Context(), backupName)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "backup not found"})
			return
		}
		filepath := backupSvcInstance.GetBackupFilePath(backupObj)
		if _, err := os.Stat(filepath); os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
			return
		}
		if err := restoreSvcInstance.Restore(c.Request.Context(), filepath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to restore backup: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "backup restored successfully"})
		return
	}

	if downloadUrl := c.Request.FormValue("downloadUrl"); downloadUrl != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "downloadUrl is not supported yet"})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "please upload a file or provide a filename, backupName, or downloadUrl"})
}

type BackupFileInfo struct {
	Filename         string `json:"filename"`
	Size             int64  `json:"size"`
	LastModifiedTime string `json:"lastModifiedTime"`
}

func ListBackupFiles(c *gin.Context) {
	if backupSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "backup service not initialized"})
		return
	}

	backups, err := backupSvcInstance.ListBackups(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list backups"})
		return
	}

	files := make([]BackupFileInfo, 0)
	for _, b := range backups {
		if b.Status.Phase == migration.BackupPhaseSucceeded && b.Status.Filename != "" {
			lastModified := ""
			if b.Status.CompletionTimestamp != nil {
				lastModified = b.Status.CompletionTimestamp.Format(time.RFC3339)
			}
			files = append(files, BackupFileInfo{
				Filename:         b.Status.Filename,
				Size:             b.Status.Size,
				LastModifiedTime: lastModified,
			})
		}
	}

	c.JSON(http.StatusOK, files)
}
