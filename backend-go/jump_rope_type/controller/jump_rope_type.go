package controller

import (
	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateRequest 종목 생성 요청
type CreateRequest struct {
	TypeName        string `json:"typeName" binding:"required"`
	TypeDescription string `json:"typeDescription"`
}

// UpdateRequest 종목 수정 요청
type UpdateRequest struct {
	TypeName        string `json:"typeName"`
	TypeDescription string `json:"typeDescription"`
}

// Create 줄넘기 종목 생성
// POST /api/v1/jump-rope-types
func Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "종목명은 필수입니다")
		return
	}

	userID, _ := c.Get("userID")

	jumpRopeType := models.JumpRopeType{
		TypeName:        req.TypeName,
		TypeDescription: req.TypeDescription,
		CreatedBy:       userID.(uint),
	}

	if err := config.DB.Create(&jumpRopeType).Error; err != nil {
		utils.InternalError(c, "종목 생성 실패")
		return
	}

	utils.Created(c, "종목 생성 성공", jumpRopeType)
}

// GetAll 줄넘기 종목 전체 조회
// GET /api/v1/jump-rope-types
func GetAll(c *gin.Context) {
	var types []models.JumpRopeType
	if err := config.DB.Find(&types).Error; err != nil {
		utils.InternalError(c, "종목 조회 실패")
		return
	}

	utils.OK(c, "종목 조회 성공", types)
}

// GetByID 줄넘기 종목 단건 조회
// GET /api/v1/jump-rope-types/:id
func GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	var jumpRopeType models.JumpRopeType
	if err := config.DB.First(&jumpRopeType, id).Error; err != nil {
		utils.NotFound(c, "종목을 찾을 수 없습니다")
		return
	}

	utils.OK(c, "종목 조회 성공", jumpRopeType)
}

// Update 줄넘기 종목 수정
// PUT /api/v1/jump-rope-types/:id
func Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	var jumpRopeType models.JumpRopeType
	if err := config.DB.First(&jumpRopeType, id).Error; err != nil {
		utils.NotFound(c, "종목을 찾을 수 없습니다")
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	if req.TypeName != "" {
		jumpRopeType.TypeName = req.TypeName
	}
	if req.TypeDescription != "" {
		jumpRopeType.TypeDescription = req.TypeDescription
	}

	if err := config.DB.Save(&jumpRopeType).Error; err != nil {
		utils.InternalError(c, "종목 수정 실패")
		return
	}

	utils.OK(c, "종목 수정 성공", jumpRopeType)
}

// Delete 줄넘기 종목 삭제
// DELETE /api/v1/jump-rope-types/:id
func Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	result := config.DB.Delete(&models.JumpRopeType{}, id)
	if result.RowsAffected == 0 {
		utils.NotFound(c, "종목을 찾을 수 없습니다")
		return
	}
	if result.Error != nil {
		utils.InternalError(c, "종목 삭제 실패")
		return
	}

	utils.OK(c, "종목 삭제 성공", nil)
}
