package handlers

import (
	"net/http"
	"golang-backend/internal/database"
	"golang-backend/internal/models"
	"github.com/gin-gonic/gin"
)

func GetOrders(c *gin.Context) {
	var orders []models.DeliveryOrder
	database.DB.Find(&orders)
	c.JSON(http.StatusOK, orders)
}

func GetMyOrders(c *gin.Context) {
	userID := c.GetInt("user_id")
	
	var orders []struct {
		models.DeliveryOrder
		AlamatPengiriman string `json:"alamat_pengiriman"`
		Pelanggan        string `json:"pelanggan"`
	}
	
	database.DB.Table("delivery_order").
		Select("delivery_order.*, sales_order.alamat_pengiriman, 'Customer' as pelanggan").
		Joins("LEFT JOIN deliveryorder_salesorder ON delivery_order.id_delivery_order = deliveryorder_salesorder.id_delivery_order").
		Joins("LEFT JOIN sales_order ON deliveryorder_salesorder.id_sales_order = sales_order.id_sales_order").
		Where("delivery_order.id_user = ?", userID).
		Find(&orders)
	
	c.JSON(http.StatusOK, orders)
}

func CreateOrder(c *gin.Context) {
	var req models.DeliveryOrder
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Create(&req)
	c.JSON(http.StatusCreated, req)
}

func UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status"`
	}
	
	c.ShouldBindJSON(&req)
	database.DB.Model(&models.DeliveryOrder{}).Where("id_delivery_order = ?", id).Update("status_deliver", req.Status)
	c.JSON(http.StatusOK, gin.H{"message": "Order updated"})
}