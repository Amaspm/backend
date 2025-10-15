package handlers

import (
	"database/sql"
	"net/http"
	"time"
	"golang-backend/internal/models"
	"golang-backend/internal/utils"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	db *sql.DB
}

func NewAuthHandler(db *sql.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	var user models.DaftarUser
	var password string
	query := `SELECT id_user, id_status, nama, email, no_hp, alamat, password, wkt_daftar 
			  FROM daftar_user WHERE email = $1`
	
	err := h.db.QueryRow(query, req.Username).Scan(
		&user.IDUser, &user.IDStatus, &user.Nama, &user.Email, &user.NoHP, 
		&user.Alamat, &password, &user.WktDaftar)
	
	if err != nil {
		if err == sql.ErrNoRows {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(password), []byte(req.Password)); err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Generate simple token (following warehouse pattern)
	token := "dms_token_" + time.Now().Format("20060102150405")

	utils.SuccessResponse(c, "Login successful", gin.H{
		"token": token,
		"user": gin.H{
			"id_user": user.IDUser,
			"nama":    user.Nama,
			"email":   user.Email,
			"no_hp":   user.NoHP,
		},
	})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		Nama     string `json:"nama" binding:"required"`
		NoHP     string `json:"no_hp"`
		Alamat   string `json:"alamat"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Check if email already exists
	var exists int
	err := h.db.QueryRow("SELECT COUNT(*) FROM daftar_user WHERE email = $1", req.Email).Scan(&exists)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Database error")
		return
	}
	if exists > 0 {
		utils.ErrorResponse(c, http.StatusConflict, "Email already registered")
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Insert user
	var userID int
	now := time.Now()
	query := `INSERT INTO daftar_user (nama, email, no_hp, alamat, password, wkt_daftar, dibuat_pada, id_status)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id_user`
	
	err = h.db.QueryRow(query, req.Nama, req.Email, req.NoHP, req.Alamat, 
		string(hashedPassword), now, now, 1).Scan(&userID)
	
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.CreatedResponse(c, "User registered successfully", gin.H{
		"user_id": userID,
		"nama":    req.Nama,
		"email":   req.Email,
	})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	var user models.DaftarUser
	query := `SELECT id_user, nama, email, no_hp, alamat, wkt_daftar FROM daftar_user WHERE id_user = $1`
	
	err := h.db.QueryRow(query, userID).Scan(
		&user.IDUser, &user.Nama, &user.Email, &user.NoHP, &user.Alamat, &user.WktDaftar)
	
	if err != nil {
		if err == sql.ErrNoRows {
			utils.ErrorResponse(c, http.StatusNotFound, "User not found")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	
	utils.SuccessResponse(c, "Profile retrieved successfully", gin.H{
		"id": user.IDUser,
		"nama": user.Nama,
		"email": user.Email,
		"no_hp": user.NoHP,
		"alamat": user.Alamat,
		"wkt_daftar": user.WktDaftar,
	})
}

// AdminLogin handles admin authentication
func (h *AuthHandler) AdminLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	var user models.DaftarUser
	var password string
	query := `SELECT id_user, id_status, nama, email, no_hp, alamat, password, wkt_daftar 
			  FROM daftar_user WHERE email = $1`
	
	err := h.db.QueryRow(query, req.Username).Scan(
		&user.IDUser, &user.IDStatus, &user.Nama, &user.Email, &user.NoHP, 
		&user.Alamat, &password, &user.WktDaftar)
	
	if err != nil {
		if err == sql.ErrNoRows {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(password), []byte(req.Password)); err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Generate simple token for admin
	token := "dms_admin_token_" + time.Now().Format("20060102150405")

	utils.SuccessResponse(c, "Admin login successful", gin.H{
		"token": token,
		"user": gin.H{
			"id_user": user.IDUser,
			"nama":    user.Nama,
			"email":   user.Email,
			"role":    "admin",
		},
	})
}