package handlers

import (
	"net/http"
	"strconv"

	"jump-rope-hist/config"
	"jump-rope-hist/models"

	"github.com/gin-gonic/gin"
)

// --- 요청 구조체 ---

// ExerciseTypeRequest 종목 생성/수정 요청
type ExerciseTypeRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// --- 관리자 핸들러 ---

// GetExerciseTypes 관리자의 운동 종목 목록 조회
// GET /api/admin/exercise-types
func GetExerciseTypes(c *gin.Context) {
	adminID := c.GetUint("userID") // 미들웨어에서 저장한 userID

	var types []models.ExerciseType
	config.DB.Where("admin_id = ?", adminID).Find(&types)

	c.JSON(http.StatusOK, types)
}

// CreateExerciseType 운동 종목 추가
// POST /api/admin/exercise-types
func CreateExerciseType(c *gin.Context) {
	adminID := c.GetUint("userID")

	var req ExerciseTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "입력값이 올바르지 않습니다"})
		return
	}

	exerciseType := models.ExerciseType{
		AdminID:     adminID,
		Name:        req.Name,
		Description: req.Description,
	}

	config.DB.Create(&exerciseType)
	c.JSON(http.StatusCreated, exerciseType)
}

// UpdateExerciseType 운동 종목 수정
// PUT /api/admin/exercise-types/:id
func UpdateExerciseType(c *gin.Context) {
	adminID := c.GetUint("userID")
	id, _ := strconv.Atoi(c.Param("id"))

	var exerciseType models.ExerciseType
	result := config.DB.Where("id = ? AND admin_id = ?", id, adminID).First(&exerciseType)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "종목을 찾을 수 없습니다"})
		return
	}

	var req ExerciseTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "입력값이 올바르지 않습니다"})
		return
	}

	config.DB.Model(&exerciseType).Updates(models.ExerciseType{
		Name:        req.Name,
		Description: req.Description,
	})

	c.JSON(http.StatusOK, exerciseType)
}

// DeleteExerciseType 운동 종목 삭제
// DELETE /api/admin/exercise-types/:id
func DeleteExerciseType(c *gin.Context) {
	adminID := c.GetUint("userID")
	id, _ := strconv.Atoi(c.Param("id"))

	result := config.DB.Where("id = ? AND admin_id = ?", id, adminID).Delete(&models.ExerciseType{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "종목을 찾을 수 없습니다"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "삭제 완료"})
}

// GetAdminUsers 관리자의 소속 유저 목록
// GET /api/admin/users
func GetAdminUsers(c *gin.Context) {
	adminID := c.GetUint("userID")

	var users []models.User
	config.DB.Where("admin_id = ?", adminID).Find(&users)

	c.JSON(http.StatusOK, users)
}

// GetAdminRecords 관리자가 소속 유저들의 기록 조회
// GET /api/admin/records
func GetAdminRecords(c *gin.Context) {
	adminID := c.GetUint("userID")

	// 관리자 소속 유저들의 기록 조회
	var records []models.Record
	config.DB.
		Joins("JOIN users ON users.id = records.user_id").
		Where("users.admin_id = ?", adminID).
		Preload("ExerciseType"). // 종목 정보도 같이 가져오기
		Find(&records)

	c.JSON(http.StatusOK, records)
}
