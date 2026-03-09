package controller

import (
	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateRequest 반 생성 요청
type CreateRequest struct {
	SchoolID  uint   `json:"school_id" binding:"required"`
	ClassName string `json:"class_name" binding:"required"`
	Grade     int    `json:"grade" binding:"required"`
	Year      string `json:"year" binding:"required"`
	Semester  string `json:"semester" binding:"required"`
}

// UpdateRequest 반 수정 요청
type UpdateRequest struct {
	SchoolID  *uint  `json:"school_id"`
	ClassName string `json:"class_name"`
	Grade     *int   `json:"grade"`
	Year      string `json:"year"`
	Semester  string `json:"semester"`
}

// Create 반 생성
// POST /api/v1/classes
func Create(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "필수 입력값을 확인해주세요 (school_id, class_name, grade, year, semester)")
		return
	}

	class := models.Classes{
		UserID:    userID.(uint),
		SchoolID:  req.SchoolID,
		ClassName: req.ClassName,
		Grade:     req.Grade,
		Year:      req.Year,
		Semester:  req.Semester,
	}

	if err := config.DB.Create(&class).Error; err != nil {
		utils.InternalError(c, "반 생성 실패")
		return
	}

	utils.Created(c, "반 생성 성공", class)
}

// GetAll 내가 만든 반 전체 조회
// GET /api/v1/classes
func GetAll(c *gin.Context) {
	userID, _ := c.Get("userID")

	var classes []models.Classes
	if err := config.DB.Where("user_id = ?", userID.(uint)).Find(&classes).Error; err != nil {
		utils.InternalError(c, "반 조회 실패")
		return
	}

	utils.OK(c, "반 조회 성공", classes)
}

// GetByID 반 단건 조회
// GET /api/v1/classes/:id
func GetByID(c *gin.Context) {
	userID, _ := c.Get("userID")

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	var class models.Classes
	if err := config.DB.Where("idx = ? AND user_id = ?", id, userID.(uint)).First(&class).Error; err != nil {
		utils.NotFound(c, "반을 찾을 수 없습니다")
		return
	}

	utils.OK(c, "반 조회 성공", class)
}

// Update 반 수정
// PUT /api/v1/classes/:id
func Update(c *gin.Context) {
	userID, _ := c.Get("userID")

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	var class models.Classes
	if err := config.DB.Where("idx = ? AND user_id = ?", id, userID.(uint)).First(&class).Error; err != nil {
		utils.NotFound(c, "반을 찾을 수 없습니다")
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	if req.SchoolID != nil {
		class.SchoolID = *req.SchoolID
	}
	if req.ClassName != "" {
		class.ClassName = req.ClassName
	}
	if req.Grade != nil {
		class.Grade = *req.Grade
	}
	if req.Year != "" {
		class.Year = req.Year
	}
	if req.Semester != "" {
		class.Semester = req.Semester
	}

	if err := config.DB.Save(&class).Error; err != nil {
		utils.InternalError(c, "반 수정 실패")
		return
	}

	utils.OK(c, "반 수정 성공", class)
}

// Delete 반 삭제
// DELETE /api/v1/classes/:id
func Delete(c *gin.Context) {
	userID, _ := c.Get("userID")

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	result := config.DB.Where("idx = ? AND user_id = ?", id, userID.(uint)).Delete(&models.Classes{})
	if result.RowsAffected == 0 {
		utils.NotFound(c, "반을 찾을 수 없습니다")
		return
	}
	if result.Error != nil {
		utils.InternalError(c, "반 삭제 실패")
		return
	}

	utils.OK(c, "반 삭제 성공", nil)
}
