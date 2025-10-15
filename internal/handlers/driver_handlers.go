package handlers

import (
	"net/http"
	"golang-backend/internal/database"
	"golang-backend/internal/models"
	"github.com/gin-gonic/gin"
)

func GetDrivers(c *gin.Context) {
	var users []models.DaftarUser
	database.DB.Find(&users)
	c.JSON(http.StatusOK, users)
}

func GetDriverById(c *gin.Context) {
	id := c.Param("id")
	var user models.DaftarUser
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Driver not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func UpdateDriver(c *gin.Context) {
	id := c.Param("id")
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := database.DB.Model(&models.DaftarUser{}).Where("id_user = ?", id).Updates(req).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Driver not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Driver updated"})
}

func DeleteDriver(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.DaftarUser{}, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Driver not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Driver deleted"})
}

func GetMyDriverProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	var user models.DaftarUser
	if err := database.DB.Where("id_user = ?", userID).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Driver profile not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func GetDriverStatistics(c *gin.Context) {
	userID := c.GetInt("user_id")
	
	// Get basic user info
	var user models.DaftarUser
	database.DB.First(&user, userID)
	
	// Get trip count
	var tripCount int64
	database.DB.Model(&models.DeliveryOrder{}).Where("id_user = ?", userID).Count(&tripCount)
	
	// Get average rating
	var avgRating float64
	database.DB.Model(&models.Rating{}).
		Joins("JOIN delivery_order ON rating.id_delivery_order = delivery_order.id_delivery_order").
		Where("delivery_order.id_user = ?", userID).
		Select("COALESCE(AVG(rating), 0)").Scan(&avgRating)
	
	c.JSON(http.StatusOK, gin.H{
		"id_driver": userID,
		"nama": user.Nama,
		"kota": "Jakarta", // Default for now
		"foto_profil": nil,
		"average_rating": avgRating,
		"total_trips": tripCount,
		"experience_years": 2.5,
	})
}