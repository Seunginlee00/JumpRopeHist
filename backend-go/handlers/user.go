package handlers

import (
	"net/http"
	"time"

	"jump-rope-hist/config"
	"jump-rope-hist/models"

	"github.com/gin-gonic/gin"
)

// --- 요청 구조체 ---

// RecordRequest 기록 입력 요청
type RecordRequest struct {
	ExerciseTypeID uint   `json:"exerciseTypeId" binding:"required"`
	Count          int    `json:"count" binding:"required"`
	Date           string `json:"date" binding:"required"` // "2026-02-27" 형식
}

// --- 유저 핸들러 ---

// GetUserExerciseTypes 소속 관리자의 운동 종목 조회
// GET /api/user/exercise-types
func GetUserExerciseTypes(c *gin.Context) {
	userID := c.GetUint("userID")

	// 먼저 유저의 소속 관리자 ID 찾기
	var user models.User
	config.DB.First(&user, userID)

	if user.AdminID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "소속 관리자가 없습니다"})
		return
	}

	// 관리자의 종목 조회
	var types []models.ExerciseType
	config.DB.Where("admin_id = ?", *user.AdminID).Find(&types)

	c.JSON(http.StatusOK, types)
}

// CreateRecord 기록 입력
// POST /api/user/records
func CreateRecord(c *gin.Context) {
	userID := c.GetUint("userID")

	var req RecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "입력값이 올바르지 않습니다"})
		return
	}

	// 날짜 파싱 ("2026-02-27" → time.Time)
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "날짜 형식이 올바르지 않습니다 (YYYY-MM-DD)"})
		return
	}

	record := models.Record{
		UserID:         userID,
		ExerciseTypeID: req.ExerciseTypeID,
		Count:          req.Count,
		Date:           date,
	}

	config.DB.Create(&record)
	c.JSON(http.StatusCreated, record)
}

// GetRecords 본인 기록 조회
// GET /api/user/records
func GetRecords(c *gin.Context) {
	userID := c.GetUint("userID")

	var records []models.Record
	config.DB.Where("user_id = ?", userID).
		Preload("ExerciseType"). // 종목 정보도 같이 가져오기
		Order("date DESC").
		Find(&records)

	c.JSON(http.StatusOK, records)
}

// GetRecordsByDate 특정 날짜 기록 조회
// GET /api/user/records/:date
func GetRecordsByDate(c *gin.Context) {
	userID := c.GetUint("userID")
	dateStr := c.Param("date")

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "날짜 형식이 올바르지 않습니다 (YYYY-MM-DD)"})
		return
	}

	var records []models.Record
	config.DB.Where("user_id = ? AND date = ?", userID, date).
		Preload("ExerciseType").
		Find(&records)

	c.JSON(http.StatusOK, records)
}
