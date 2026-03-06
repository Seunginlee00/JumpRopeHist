package controller

import (
	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateRequest 학교 생성 요청
type CreateRequest struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address"`
}

// UpdateRequest 학교 수정 요청
type UpdateRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

// Create 학교 생성
// POST /api/v1/schools
func Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "학교명은 필수입니다")
		return
	}

	school := models.Schools{
		Name:    req.Name,
		Address: req.Address,
	}

	if err := config.DB.Create(&school).Error; err != nil {
		utils.InternalError(c, "학교 생성 실패")
		return
	}

	utils.Created(c, "학교 생성 성공", school)
}

// GetAll 학교 전체 조회
// GET /api/v1/schools
func GetAll(c *gin.Context) {
	var schools []models.Schools
	if err := config.DB.Find(&schools).Error; err != nil {
		utils.InternalError(c, "학교 조회 실패")
		return
	}

	utils.OK(c, "학교 조회 성공", schools)
}

// GetByID 학교 단건 조회
// GET /api/v1/schools/:id
func GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	var school models.Schools
	if err := config.DB.First(&school, id).Error; err != nil {
		utils.NotFound(c, "학교를 찾을 수 없습니다")
		return
	}

	utils.OK(c, "학교 조회 성공", school)
}

// Update 학교 수정
// PUT /api/v1/schools/:id
func Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	var school models.Schools
	if err := config.DB.First(&school, id).Error; err != nil {
		utils.NotFound(c, "학교를 찾을 수 없습니다")
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	if req.Name != "" {
		school.Name = req.Name
	}
	if req.Address != "" {
		school.Address = req.Address
	}

	if err := config.DB.Save(&school).Error; err != nil {
		utils.InternalError(c, "학교 수정 실패")
		return
	}

	utils.OK(c, "학교 수정 성공", school)
}

// Delete 학교 삭제
// DELETE /api/v1/schools/:id
func Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	result := config.DB.Delete(&models.Schools{}, id)
	if result.RowsAffected == 0 {
		utils.NotFound(c, "학교를 찾을 수 없습니다")
		return
	}
	if result.Error != nil {
		utils.InternalError(c, "학교 삭제 실패")
		return
	}

	utils.OK(c, "학교 삭제 성공", nil)
}
