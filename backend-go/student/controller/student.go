package controller

import (
	"fmt"
	"strconv"

	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// CreateRequest 학생 생성 요청
type CreateRequest struct {
	Name            string `json:"name" binding:"required"`
	ParentID        *uint  `json:"parentId"`
	Year            string `json:"year" binding:"required"`
	Semester        string `json:"semester" binding:"required"`
	Grade           int    `json:"grade" binding:"required"`
	Class           int    `json:"class" binding:"required"`
	StudentNo       *int   `json:"studentNo"`
	EnrollmentOrder int    `json:"enrollmentOrder" binding:"required"`
}

// UpdateRequest 학생 수정 요청
type UpdateRequest struct {
	Name     string `json:"name"`
	ParentID *uint  `json:"parentId"`
}

// Create 학생 생성
// POST /api/v1/students
func Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		student := models.Students{
			Name:     req.Name,
			ParentID: req.ParentID,
		}
		if err := tx.Create(&student).Error; err != nil {
			return err
		}

		studentInfo := models.StudentInfo{
			StudentID:       student.IDX,
			EnrollmentOrder: req.EnrollmentOrder,
			Year:            req.Year,
			Semester:        req.Semester,
			Grade:           req.Grade,
			Class:           req.Class,
			StudentNo:       req.StudentNo,
		}
		if err := tx.Create(&studentInfo).Error; err != nil {
			return err
		}

		utils.Created(c, "학생 생성 성공", gin.H{
			"student":     student,
			"studentInfo": studentInfo,
		})
		return nil
	})

	if err != nil {
		utils.InternalError(c, "학생 생성 실패")
	}
}

// BulkCreate 학생 대량 생성
// POST /api/v1/students/bulk
func BulkCreate(c *gin.Context) {
	var reqs []CreateRequest
	if err := c.ShouldBindJSON(&reqs); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	if len(reqs) == 0 {
		utils.BadRequest(c, "학생 데이터가 없습니다")
		return
	}

	var created []gin.H
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		for i, req := range reqs {
			if req.Name == "" || req.Year == "" || req.Semester == "" || req.Grade == 0 || req.Class == 0 {
				return fmt.Errorf("%d번째 학생 데이터가 올바르지 않습니다", i+1)
			}

			student := models.Students{
				Name:     req.Name,
				ParentID: req.ParentID,
			}
			if err := tx.Create(&student).Error; err != nil {
				return err
			}

			studentInfo := models.StudentInfo{
				StudentID:       student.IDX,
				EnrollmentOrder: req.EnrollmentOrder,
				Year:            req.Year,
				Semester:        req.Semester,
				Grade:           req.Grade,
				Class:           req.Class,
				StudentNo:       req.StudentNo,
			}
			if err := tx.Create(&studentInfo).Error; err != nil {
				return err
			}

			created = append(created, gin.H{
				"student":     student,
				"studentInfo": studentInfo,
			})
		}
		return nil
	})

	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Created(c, fmt.Sprintf("%d명 학생 생성 성공", len(created)), created)
}

// UploadExcel 엑셀 파일로 학생 대량 등록
// POST /api/v1/students/upload-excel
func UploadExcel(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "엑셀 파일이 필요합니다")
		return
	}

	src, err := file.Open()
	if err != nil {
		utils.InternalError(c, "파일 열기 실패")
		return
	}
	defer src.Close()

	f, err := excelize.OpenReader(src)
	if err != nil {
		utils.BadRequest(c, "엑셀 파일을 읽을 수 없습니다")
		return
	}
	defer f.Close()

	rows, err := f.GetRows("학생목록")
	if err != nil {
		utils.BadRequest(c, "시트명이 '학생목록'이어야 합니다")
		return
	}

	if len(rows) < 2 {
		utils.BadRequest(c, "데이터가 없습니다 (헤더 제외 1행 이상 필요)")
		return
	}

	var created []gin.H
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		for i, row := range rows[1:] { // 헤더 스킵
			if len(row) < 6 {
				return fmt.Errorf("%d행: 필수 항목이 부족합니다 (이름, 연도, 학기, 학년, 반, 등록순서)", i+2)
			}

			name := row[0]
			year := row[1]
			semester := row[2]

			grade, err := strconv.Atoi(row[3])
			if err != nil {
				return fmt.Errorf("%d행: 학년이 숫자가 아닙니다", i+2)
			}

			class, err := strconv.Atoi(row[4])
			if err != nil {
				return fmt.Errorf("%d행: 반이 숫자가 아닙니다", i+2)
			}

			enrollmentOrder, err := strconv.Atoi(row[5])
			if err != nil {
				return fmt.Errorf("%d행: 등록순서가 숫자가 아닙니다", i+2)
			}

			var studentNo *int
			if len(row) >= 7 && row[6] != "" {
				no, err := strconv.Atoi(row[6])
				if err != nil {
					return fmt.Errorf("%d행: 번호가 숫자가 아닙니다", i+2)
				}
				studentNo = &no
			}

			student := models.Students{Name: name}
			if err := tx.Create(&student).Error; err != nil {
				return err
			}

			studentInfo := models.StudentInfo{
				StudentID:       student.IDX,
				EnrollmentOrder: enrollmentOrder,
				Year:            year,
				Semester:        semester,
				Grade:           grade,
				Class:           class,
				StudentNo:       studentNo,
			}
			if err := tx.Create(&studentInfo).Error; err != nil {
				return err
			}

			created = append(created, gin.H{
				"student":     student,
				"studentInfo": studentInfo,
			})
		}
		return nil
	})

	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Created(c, fmt.Sprintf("엑셀 업로드 성공: %d명 등록", len(created)), created)
}

// DownloadTemplate 엑셀 템플릿 다운로드
// GET /api/v1/students/template
func DownloadTemplate(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "학생목록"
	f.SetSheetName("Sheet1", sheet)

	// 헤더
	headers := []string{"이름", "연도", "학기", "학년", "반", "등록순서", "번호"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	// 헤더 스타일
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#D9E1F2"}},
		Alignment: &excelize.Alignment{Horizontal: "center"},
		Border: []excelize.Border{
			{Type: "bottom", Color: "#000000", Style: 1},
		},
	})
	f.SetCellStyle(sheet, "A1", "G1", style)

	// 예시 데이터
	examples := [][]interface{}{
		{"홍길동", "2026", "1", 3, 2, 1, 15},
		{"김철수", "2026", "1", 3, 2, 2, 16},
	}
	for i, row := range examples {
		for j, val := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			f.SetCellValue(sheet, cell, val)
		}
	}

	// 열 너비 설정
	f.SetColWidth(sheet, "A", "A", 12)
	f.SetColWidth(sheet, "B", "B", 10)
	f.SetColWidth(sheet, "C", "C", 8)
	f.SetColWidth(sheet, "D", "D", 8)
	f.SetColWidth(sheet, "E", "E", 8)
	f.SetColWidth(sheet, "F", "F", 12)
	f.SetColWidth(sheet, "G", "G", 8)

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=student_template.xlsx")

	if err := f.Write(c.Writer); err != nil {
		utils.InternalError(c, "템플릿 생성 실패")
		return
	}
}

// GetAll 학생 전체 조회
// GET /api/v1/students
func GetAll(c *gin.Context) {
	var students []models.Students
	if err := config.DB.Find(&students).Error; err != nil {
		utils.InternalError(c, "학생 조회 실패")
		return
	}

	utils.OK(c, "학생 조회 성공", students)
}

// GetByID 학생 단건 조회 (상세정보 포함)
// GET /api/v1/students/:id
func GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	var student models.Students
	if err := config.DB.First(&student, id).Error; err != nil {
		utils.NotFound(c, "학생을 찾을 수 없습니다")
		return
	}

	var infos []models.StudentInfo
	config.DB.Where("student_id = ?", id).Find(&infos)

	utils.OK(c, "학생 조회 성공", gin.H{
		"student":     student,
		"studentInfo": infos,
	})
}

// Update 학생 기본정보 수정
// PUT /api/v1/students/:id
func Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	var student models.Students
	if err := config.DB.First(&student, id).Error; err != nil {
		utils.NotFound(c, "학생을 찾을 수 없습니다")
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}

	if req.Name != "" {
		student.Name = req.Name
	}
	if req.ParentID != nil {
		student.ParentID = req.ParentID
	}

	if err := config.DB.Save(&student).Error; err != nil {
		utils.InternalError(c, "학생 수정 실패")
		return
	}

	utils.OK(c, "학생 수정 성공", student)
}

// Delete 학생 삭제 (상세정보도 함께)
// DELETE /api/v1/students/:id
func Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "유효하지 않은 ID입니다")
		return
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		// 상세정보 먼저 삭제
		if err := tx.Where("student_id = ?", id).Delete(&models.StudentInfo{}).Error; err != nil {
			return err
		}
		// 학생 삭제
		result := tx.Delete(&models.Students{}, id)
		if result.RowsAffected == 0 {
			return fmt.Errorf("not_found")
		}
		return result.Error
	})

	if err != nil {
		if err.Error() == "not_found" {
			utils.NotFound(c, "학생을 찾을 수 없습니다")
		} else {
			utils.InternalError(c, "학생 삭제 실패")
		}
		return
	}

	utils.OK(c, "학생 삭제 성공", nil)
}
