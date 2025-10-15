package handlers

import (
	"net/http"
	"golang-backend/internal/database"
	"golang-backend/internal/models"
	"github.com/gin-gonic/gin"
)

func GetVehicles(c *gin.Context) {
	var vehicles []models.ArmadaTMS
	database.DB.Find(&vehicles)
	c.JSON(http.StatusOK, vehicles)
}

func GetVehicleById(c *gin.Context) {
	id := c.Param("id")
	var vehicle models.ArmadaTMS
	if err := database.DB.First(&vehicle, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vehicle not found"})
		return
	}
	c.JSON(http.StatusOK, vehicle)
}

func CreateVehicle(c *gin.Context) {
	var vehicle models.ArmadaTMS
	if err := c.ShouldBindJSON(&vehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&vehicle)
	c.JSON(http.StatusCreated, vehicle)
}

func UpdateVehicle(c *gin.Context) {
	id := c.Param("id")
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := database.DB.Model(&models.ArmadaTMS{}).Where("id_armada = ?", id).Updates(req).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vehicle not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Vehicle updated"})
}

func DeleteVehicle(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.ArmadaTMS{}, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vehicle not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Vehicle deleted"})
}