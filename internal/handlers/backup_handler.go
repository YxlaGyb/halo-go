package handlers

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"openolah/internal/backup"
	"openolah/internal/extension/resource"
)

var backupExtClient resource.ExtensionClient

func SetBackupClient(client resource.ExtensionClient) {
	backupExtClient = client
}

var backupSvcInstance *backup.BackupService
var restoreSvcInstance *backup.RestoreService

func InitBackupServices() {
	if backupExtClient != nil {
		backupSvcInstance = backup.NewBackupService(backupExtClient)
		restoreSvcInstance = backup.NewRestoreService(backupExtClient)
	}
}

type BackupFile struct {
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	ModifiedTime string `json:"modified_time"`
}

func ListBackups(c *gin.Context) {
	if backupSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "backup service not initialized"})
		return
	}

	files, err := backupSvcInstance.ListBackups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list backups"})
		return
	}

	backups := make([]BackupFile, len(files))
	for i, file := range files {
		backups[i] = BackupFile{
			Name:         file.Name(),
			Size:         file.Size(),
			ModifiedTime: file.ModTime().Format("2006-01-02 15:04:05"),
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": backups,
		"total": len(backups),
	})
}

func CreateBackup(c *gin.Context) {
	if backupSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "backup service not initialized"})
		return
	}

	filename, err := backupSvcInstance.CreateBackup()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create backup: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "backup created successfully",
		"filename": filename,
	})
}

func DownloadBackup(c *gin.Context) {
	filename := c.Param("filename")
	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename is required"})
		return
	}

	filepath := backupSvcInstance.GetBackupPath(filename)
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
		return
	}

	c.File(filepath)
}

type RestoreRequest struct {
	Filename string `json:"filename" binding:"required"`
}

func RestoreBackup(c *gin.Context) {
	if restoreSvcInstance == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "restore service not initialized"})
		return
	}

	var req RestoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename is required"})
		return
	}

	filepath := backupSvcInstance.GetBackupPath(req.Filename)
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
		return
	}

	if err := restoreSvcInstance.RestoreFromFile(filepath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to restore backup: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "backup restored successfully"})
}

func DeleteBackup(c *gin.Context) {
	filename := c.Param("filename")
	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename is required"})
		return
	}

	filepath := backupSvcInstance.GetBackupPath(filename)
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
		return
	}

	if err := os.Remove(filepath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete backup"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "backup deleted successfully"})
}
