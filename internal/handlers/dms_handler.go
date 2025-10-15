package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"golang-backend/internal/models"
	"golang-backend/internal/utils"
	"github.com/gin-gonic/gin"
)

type DMSHandler struct {
	db *sql.DB
}

func NewDMSHandler(db *sql.DB) *DMSHandler {
	return &DMSHandler{db: db}
}

// GetDrivers retrieves all drivers
func (h *DMSHandler) GetDrivers(c *gin.Context) {
	query := `SELECT id_user, nama, email, no_hp, alamat, wkt_daftar FROM daftar_user ORDER BY id_user`
	rows, err := h.db.Query(query)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var drivers []models.DaftarUser
	for rows.Next() {
		var driver models.DaftarUser
		err := rows.Scan(&driver.IDUser, &driver.Nama, &driver.Email, &driver.NoHP, &driver.Alamat, &driver.WktDaftar)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
			return
		}
		drivers = append(drivers, driver)
	}

	utils.SuccessResponse(c, "Drivers retrieved successfully", drivers)
}

// GetDriverById retrieves a specific driver
func (h *DMSHandler) GetDriverById(c *gin.Context) {
	id := c.Param("id")
	var driver models.DaftarUser
	query := `SELECT id_user, nama, email, no_hp, alamat, wkt_daftar FROM daftar_user WHERE id_user = $1`
	
	err := h.db.QueryRow(query, id).Scan(&driver.IDUser, &driver.Nama, &driver.Email, &driver.NoHP, &driver.Alamat, &driver.WktDaftar)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.ErrorResponse(c, http.StatusNotFound, "Driver not found")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, "Driver retrieved successfully", driver)
}

// UpdateDriver updates driver information
func (h *DMSHandler) UpdateDriver(c *gin.Context) {
	id := c.Param("id")
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Build dynamic update query
	query := `UPDATE daftar_user SET diubah_pada = NOW()`
	args := []interface{}{}
	argIndex := 1

	if nama, ok := req["nama"]; ok {
		query += `, nama = $` + strconv.Itoa(argIndex)
		args = append(args, nama)
		argIndex++
	}
	if email, ok := req["email"]; ok {
		query += `, email = $` + strconv.Itoa(argIndex)
		args = append(args, email)
		argIndex++
	}
	if noHP, ok := req["no_hp"]; ok {
		query += `, no_hp = $` + strconv.Itoa(argIndex)
		args = append(args, noHP)
		argIndex++
	}
	if alamat, ok := req["alamat"]; ok {
		query += `, alamat = $` + strconv.Itoa(argIndex)
		args = append(args, alamat)
		argIndex++
	}

	query += ` WHERE id_user = $` + strconv.Itoa(argIndex)
	args = append(args, id)

	result, err := h.db.Exec(query, args...)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		utils.ErrorResponse(c, http.StatusNotFound, "Driver not found")
		return
	}

	utils.SuccessResponse(c, "Driver updated successfully", nil)
}

// DeleteDriver deletes a driver
func (h *DMSHandler) DeleteDriver(c *gin.Context) {
	id := c.Param("id")
	query := `DELETE FROM daftar_user WHERE id_user = $1`
	
	result, err := h.db.Exec(query, id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		utils.ErrorResponse(c, http.StatusNotFound, "Driver not found")
		return
	}

	utils.SuccessResponse(c, "Driver deleted successfully", nil)
}

// GetMyDriverProfile gets current driver's profile
func (h *DMSHandler) GetMyDriverProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	var driver models.DaftarUser
	query := `SELECT id_user, nama, email, no_hp, alamat, wkt_daftar FROM daftar_user WHERE id_user = $1`
	
	err := h.db.QueryRow(query, userID).Scan(&driver.IDUser, &driver.Nama, &driver.Email, &driver.NoHP, &driver.Alamat, &driver.WktDaftar)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.ErrorResponse(c, http.StatusNotFound, "Driver profile not found")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, "Driver profile retrieved successfully", driver)
}

// GetDriverStatistics gets driver statistics
func (h *DMSHandler) GetDriverStatistics(c *gin.Context) {
	userID := c.GetInt("user_id")
	
	// Get basic user info
	var driver models.DaftarUser
	userQuery := `SELECT id_user, nama FROM daftar_user WHERE id_user = $1`
	err := h.db.QueryRow(userQuery, userID).Scan(&driver.IDUser, &driver.Nama)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Driver not found")
		return
	}
	
	// Get trip count
	var tripCount int64
	tripQuery := `SELECT COUNT(*) FROM delivery_order WHERE id_user = $1`
	h.db.QueryRow(tripQuery, userID).Scan(&tripCount)
	
	// Get average rating
	var avgRating float64
	ratingQuery := `SELECT COALESCE(AVG(r.rating), 0) 
					FROM rating r 
					JOIN delivery_order d ON r.id_delivery_order = d.id_delivery_order 
					WHERE d.id_user = $1`
	h.db.QueryRow(ratingQuery, userID).Scan(&avgRating)
	
	stats := gin.H{
		"id_driver": userID,
		"nama": driver.Nama,
		"kota": "Jakarta", // Default for now
		"foto_profil": nil,
		"average_rating": avgRating,
		"total_trips": tripCount,
		"experience_years": 2.5,
	}

	utils.SuccessResponse(c, "Driver statistics retrieved successfully", stats)
}

// UpdateDriverStatus updates driver status
func (h *DMSHandler) UpdateDriverStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	query := `UPDATE daftar_user SET id_status = 1, diubah_pada = NOW() WHERE id_user = $1`
	result, err := h.db.Exec(query, id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		utils.ErrorResponse(c, http.StatusNotFound, "Driver not found")
		return
	}

	utils.SuccessResponse(c, "Driver status updated successfully", nil)
}

// GetDashboardStats gets dashboard statistics
func (h *DMSHandler) GetDashboardStats(c *gin.Context) {
	var totalDrivers, totalOrders int64
	
	// Get total drivers
	driverQuery := `SELECT COUNT(*) FROM daftar_user`
	h.db.QueryRow(driverQuery).Scan(&totalDrivers)
	
	// Get total orders
	orderQuery := `SELECT COUNT(*) FROM delivery_order`
	h.db.QueryRow(orderQuery).Scan(&totalOrders)
	
	stats := gin.H{
		"total_drivers": totalDrivers,
		"active_drivers": totalDrivers, // Simplified
		"total_orders": totalOrders,
		"pending_orders": 0, // Simplified
	}

	utils.SuccessResponse(c, "Dashboard statistics retrieved successfully", stats)
}