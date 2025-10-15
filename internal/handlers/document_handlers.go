package handlers

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"golang-backend/internal/database"
	"golang-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// generateFileName creates filename based on document type
func generateFileName(fileData []byte, docType string) string {
	switch docType {
	case "KTP", "SIM", "CERTIFICATE":
		// SHA-256 for legal documents
		hash := sha256.Sum256(fileData)
		return fmt.Sprintf("%x.jpg", hash)
	case "PHOTO":
		// Timestamp for profile photos
		timestamp := time.Now().Unix()
		return fmt.Sprintf("photo_%d.jpg", timestamp)
	default:
		timestamp := time.Now().Unix()
		return fmt.Sprintf("unknown_%d.jpg", timestamp)
	}
}

// validateFile validates file size and type
func validateFile(fileData []byte) error {
	// File size validation (5MB)
	if len(fileData) > 5*1024*1024 {
		return fmt.Errorf("file too large, maximum 5MB allowed")
	}

	// File type validation
	contentType := http.DetectContentType(fileData)
	if contentType != "image/jpeg" && contentType != "image/png" {
		return fmt.Errorf("invalid file type, only JPEG and PNG allowed")
	}

	return nil
}

// saveFileToSystem saves file to file system
func saveFileToSystem(fileData []byte, userID int, docType, fileName string) (string, error) {
	// Create directory structure
	uploadDir := fmt.Sprintf("uploads/drivers/%d/%s", userID, docType)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %v", err)
	}

	// Full file path
	filePath := filepath.Join(uploadDir, fileName)

	// Save file
	if err := ioutil.WriteFile(filePath, fileData, 0644); err != nil {
		return "", fmt.Errorf("failed to save file: %v", err)
	}

	return filePath, nil
}

// saveFileMetadata saves file metadata to database
func saveFileMetadata(userID int, fileName, filePath, docType string) (*models.Attachment, error) {
	// Get file type ID
	var fileType models.JenisFile
	if err := database.DB.Where("jenis_file = ?", docType).First(&fileType).Error; err != nil {
		return nil, fmt.Errorf("file type not found: %v", err)
	}

	// Create attachment record
	attachment := models.Attachment{
		NamaFile:    fileName,
		PathFile:    filePath,
		IDJenisFile: fileType.IDJenisFile,
		TglUpload:   time.Now(),
		DeleteFlag:  false,
		DibuatOleh:  userID,
		DibuatPada:  time.Now(),
	}

	if err := database.DB.Create(&attachment).Error; err != nil {
		return nil, fmt.Errorf("failed to save attachment: %v", err)
	}

	// Link to driver
	attachmentDriver := models.AttachmentDriver{
		IDAttachment: attachment.IDAttachment,
		IDUser:       userID,
	}

	if err := database.DB.Create(&attachmentDriver).Error; err != nil {
		return nil, fmt.Errorf("failed to link attachment to driver: %v", err)
	}

	return &attachment, nil
}

// UploadKTP handles KTP document upload
func UploadKTP(c *gin.Context) {
	userID := c.GetInt("user_id")

	var req struct {
		Base64Data string `json:"base64_data" binding:"required"`
		NIK        string `json:"nik"`
		Nama       string `json:"nama"`
		TTL        string `json:"ttl"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Decode Base64
	fileData, err := base64.StdEncoding.DecodeString(req.Base64Data)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid base64 data"})
		return
	}

	// Validate file
	if err := validateFile(fileData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate filename
	fileName := generateFileName(fileData, "KTP")

	// Save to file system
	filePath, err := saveFileToSystem(fileData, userID, "ktp", fileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Save metadata
	attachment, err := saveFileMetadata(userID, fileName, filePath, "KTP")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "KTP uploaded successfully",
		"file_id":     attachment.IDAttachment,
		"file_path":   filePath,
		"upload_date": attachment.TglUpload,
	})
}

// UploadSIM handles SIM document upload
func UploadSIM(c *gin.Context) {
	userID := c.GetInt("user_id")

	var req struct {
		Base64Data string `json:"base64_data" binding:"required"`
		NoSIM      string `json:"no_sim"`
		Kategori   string `json:"kategori"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Decode Base64
	fileData, err := base64.StdEncoding.DecodeString(req.Base64Data)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid base64 data"})
		return
	}

	// Validate file
	if err := validateFile(fileData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate filename
	fileName := generateFileName(fileData, "SIM")

	// Save to file system
	filePath, err := saveFileToSystem(fileData, userID, "sim", fileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Save metadata
	attachment, err := saveFileMetadata(userID, fileName, filePath, "SIM")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "SIM uploaded successfully",
		"file_id":     attachment.IDAttachment,
		"file_path":   filePath,
		"upload_date": attachment.TglUpload,
	})
}

// UploadCertificate handles certificate upload
func UploadCertificate(c *gin.Context) {
	userID := c.GetInt("user_id")

	var req struct {
		Base64Data string `json:"base64_data" binding:"required"`
		JenisSertifikat string `json:"jenis_sertifikat"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Decode Base64
	fileData, err := base64.StdEncoding.DecodeString(req.Base64Data)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid base64 data"})
		return
	}

	// Validate file
	if err := validateFile(fileData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate filename
	fileName := generateFileName(fileData, "CERTIFICATE")

	// Save to file system
	filePath, err := saveFileToSystem(fileData, userID, "certificate", fileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Save metadata
	attachment, err := saveFileMetadata(userID, fileName, filePath, "CERTIFICATE")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Certificate uploaded successfully",
		"file_id":     attachment.IDAttachment,
		"file_path":   filePath,
		"upload_date": attachment.TglUpload,
	})
}

// UploadPhoto handles profile photo upload
func UploadPhoto(c *gin.Context) {
	userID := c.GetInt("user_id")

	var req struct {
		Base64Data string `json:"base64_data" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Decode Base64
	fileData, err := base64.StdEncoding.DecodeString(req.Base64Data)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid base64 data"})
		return
	}

	// Validate file
	if err := validateFile(fileData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate filename (timestamp for photos)
	fileName := generateFileName(fileData, "PHOTO")

	// Save to file system
	filePath, err := saveFileToSystem(fileData, userID, "photo", fileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Save metadata
	attachment, err := saveFileMetadata(userID, fileName, filePath, "PHOTO")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Photo uploaded successfully",
		"file_id":     attachment.IDAttachment,
		"file_path":   filePath,
		"upload_date": attachment.TglUpload,
	})
}

// GetDriverDocuments returns all documents for logged-in driver
func GetDriverDocuments(c *gin.Context) {
	userID := c.GetInt("user_id")

	var attachments []models.Attachment
	err := database.DB.
		Joins("JOIN attachment_driver ON attachment.id_attachment = attachment_driver.id_attachment").
		Joins("JOIN jenis_file ON attachment.id_jenis_file = jenis_file.id_jenis_file").
		Where("attachment_driver.id_user = ? AND attachment.delete_flag = false", userID).
		Select("attachment.*, jenis_file.jenis_file").
		Find(&attachments).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get documents"})
		return
	}

	c.JSON(http.StatusOK, attachments)
}

// GetDocumentByType returns specific document type for logged-in driver
func GetDocumentByType(c *gin.Context) {
	userID := c.GetInt("user_id")
	docType := c.Param("type")

	var attachment models.Attachment
	err := database.DB.
		Joins("JOIN attachment_driver ON attachment.id_attachment = attachment_driver.id_attachment").
		Joins("JOIN jenis_file ON attachment.id_jenis_file = jenis_file.id_jenis_file").
		Where("attachment_driver.id_user = ? AND jenis_file.jenis_file = ? AND attachment.delete_flag = false", userID, docType).
		First(&attachment).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	c.JSON(http.StatusOK, attachment)
}

// ViewFile serves file with authentication check
func ViewFile(c *gin.Context) {
	userID := c.GetInt("user_id")
	attachmentID := c.Param("attachment_id")

	// Verify user owns this file
	var count int64
	database.DB.Model(&models.AttachmentDriver{}).
		Where("id_attachment = ? AND id_user = ?", attachmentID, userID).
		Count(&count)

	if count == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Get file path
	var attachment models.Attachment
	if err := database.DB.First(&attachment, attachmentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	// Serve file
	c.File(attachment.PathFile)
}

// DeleteDocument soft deletes a document
func DeleteDocument(c *gin.Context) {
	userID := c.GetInt("user_id")
	attachmentID := c.Param("attachment_id")

	// Verify user owns this file
	var count int64
	database.DB.Model(&models.AttachmentDriver{}).
		Where("id_attachment = ? AND id_user = ?", attachmentID, userID).
		Count(&count)

	if count == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Soft delete
	err := database.DB.Model(&models.Attachment{}).
		Where("id_attachment = ?", attachmentID).
		Update("delete_flag", true).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete document"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Document deleted successfully"})
}

// CompleteDocuments marks document submission as complete
func CompleteDocuments(c *gin.Context) {
	userID := c.GetInt("user_id")
	
	// This is a placeholder for document completion logic
	// In a real implementation, this might update user status or trigger workflows
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Documents completed successfully",
		"user_id": userID,
	})
}