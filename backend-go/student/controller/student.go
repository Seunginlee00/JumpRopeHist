package controller

import (
	"encoding/csv"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// CreateRequest 학생 생성 요청
type CreateRequest struct {
	ClassID            uint   `json:"class_id" binding:"required"`
	Name               string `json:"name" binding:"required"`
	Gender             string `json:"gender"`
	StudentPhone       string `json:"student_phone"`
	StudentNo          *int   `json:"student_no"`
	ParentName         string `json:"parent_name"`
	ParentPhone        string `json:"parent_phone"`
	ParentRelationship string `json:"parent_relationship"`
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
	class, err := ownedClassFromRequest(c, req.ClassID)
	if err != nil {
		utils.Forbidden(c, err.Error())
		return
	}

	var result StudentResponse
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = createStudent(tx, class, req)
		return err
	})

	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	utils.Created(c, "학생 생성 성공", result)
}

type StudentResponse struct {
	ID                 uint   `json:"idx"`
	Name               string `json:"name"`
	Gender             string `json:"gender"`
	StudentPhone       string `json:"student_phone"`
	StudentNo          *int   `json:"student_no"`
	ParentName         string `json:"parent_name"`
	ParentPhone        string `json:"parent_phone"`
	ParentRelationship string `json:"parent_relationship"`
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

	var class models.Classes
	var created []StudentResponse
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		for i, req := range reqs {
			if i == 0 {
				loaded, err := ownedClassFromRequest(c, req.ClassID)
				if err != nil {
					return err
				}
				class = loaded
			} else if req.ClassID != class.IDX {
				return fmt.Errorf("대량 등록은 하나의 반만 선택할 수 있습니다")
			}
			student, err := createStudent(tx, class, req)
			if err != nil {
				return fmt.Errorf("%d번째 학생: %w", i+1, err)
			}
			created = append(created, student)
		}
		return nil
	})

	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Created(c, fmt.Sprintf("%d명 학생 생성 성공", len(created)), created)
}

// UploadExcel CSV 또는 엑셀 파일로 학생을 대량 등록한다.
// POST /api/v1/students/upload-excel
func UploadExcel(c *gin.Context) {
	classID, err := strconv.ParseUint(c.PostForm("class_id"), 10, 64)
	if err != nil || classID == 0 {
		utils.BadRequest(c, "class_id가 필요합니다")
		return
	}
	class, err := ownedClassFromRequest(c, uint(classID))
	if err != nil {
		utils.Forbidden(c, err.Error())
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "CSV 또는 엑셀 파일이 필요합니다")
		return
	}

	src, err := file.Open()
	if err != nil {
		utils.InternalError(c, "파일 열기 실패")
		return
	}
	defer src.Close()

	var rows [][]string
	if strings.EqualFold(filepath.Ext(file.Filename), ".csv") {
		rows, err = csv.NewReader(src).ReadAll()
	} else {
		f, openErr := excelize.OpenReader(src)
		if openErr != nil {
			utils.BadRequest(c, "CSV 또는 .xlsx 엑셀 파일만 업로드할 수 있습니다")
			return
		}
		defer f.Close()
		rows, err = f.GetRows("학생목록")
	}
	if err != nil {
		utils.BadRequest(c, "파일을 읽을 수 없습니다. 엑셀은 시트명이 '학생목록'이어야 합니다")
		return
	}

	if len(rows) < 2 {
		utils.BadRequest(c, "데이터가 없습니다 (헤더 제외 1행 이상 필요)")
		return
	}

	var created []StudentResponse
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		for i, row := range rows[1:] {
			if len(row) == 0 || strings.TrimSpace(row[0]) == "" {
				continue
			}
			req, err := createRequestFromRow(uint(classID), row)
			if err != nil {
				return fmt.Errorf("%d행: %w", i+2, err)
			}
			student, err := createStudent(tx, class, req)
			if err != nil {
				return fmt.Errorf("%d행: %w", i+2, err)
			}
			created = append(created, student)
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
	headers := []string{"이름", "성별", "학생번호", "학생연락처", "보호자이름", "보호자연락처", "관계"}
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
		{"홍길동", "남", 1, "", "홍보호자", "010-1234-5678", "부"},
		{"김영희", "여", 2, "", "김보호자", "010-2345-6789", "모"},
	}
	for i, row := range examples {
		for j, val := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			f.SetCellValue(sheet, cell, val)
		}
	}

	// 열 너비 설정
	f.SetColWidth(sheet, "A", "A", 12)
	f.SetColWidth(sheet, "B", "D", 12)
	f.SetColWidth(sheet, "E", "G", 18)

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=student_template.xlsx")

	if err := f.Write(c.Writer); err != nil {
		utils.InternalError(c, "템플릿 생성 실패")
		return
	}
}

// GetAll returns students enrolled in one class owned by the current user.
// GET /api/v1/students?class_id=1
func GetAll(c *gin.Context) {
	classID, err := strconv.ParseUint(c.Query("class_id"), 10, 64)
	if err != nil || classID == 0 {
		utils.BadRequest(c, "class_id가 필요합니다")
		return
	}
	if _, err := ownedClassFromRequest(c, uint(classID)); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}

	var infos []models.StudentInfo
	if err := config.DB.Where("class_id = ?", uint(classID)).Order("student_no ASC NULLS LAST, enrollment_order ASC").Find(&infos).Error; err != nil {
		utils.InternalError(c, "학생 조회 실패")
		return
	}

	students := make([]StudentResponse, 0, len(infos))
	for _, info := range infos {
		var student models.Students
		if err := config.DB.First(&student, info.StudentID).Error; err != nil {
			continue
		}
		response := StudentResponse{ID: student.IDX, Name: student.Name, Gender: student.Gender, StudentPhone: student.StudentPhone, StudentNo: info.StudentNo}
		var link models.StudentParents
		if err := config.DB.Where("student_id = ?", student.IDX).Order("is_primary DESC, idx ASC").First(&link).Error; err == nil {
			var parent models.Parents
			if err := config.DB.First(&parent, link.ParentID).Error; err == nil {
				response.ParentName = parent.ParentName
				response.ParentPhone = parent.ParentPhone
				response.ParentRelationship = link.Relationship
			}
		}
		students = append(students, response)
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

func ownedClassFromRequest(c *gin.Context, classID uint) (models.Classes, error) {
	value, exists := c.Get("userID")
	if !exists {
		return models.Classes{}, fmt.Errorf("로그인이 필요합니다")
	}
	userID, ok := value.(uint)
	if !ok || userID == 0 {
		return models.Classes{}, fmt.Errorf("사용자 정보를 확인할 수 없습니다")
	}
	var class models.Classes
	if err := config.DB.Where("idx = ? AND user_id = ?", classID, userID).First(&class).Error; err != nil {
		return models.Classes{}, fmt.Errorf("내가 만든 반만 선택할 수 있습니다")
	}
	return class, nil
}

func createRequestFromRow(classID uint, row []string) (CreateRequest, error) {
	if len(row) < 1 || strings.TrimSpace(row[0]) == "" {
		return CreateRequest{}, fmt.Errorf("학생 이름이 필요합니다")
	}
	req := CreateRequest{ClassID: classID, Name: strings.TrimSpace(row[0])}
	if len(row) > 1 {
		req.Gender = strings.TrimSpace(row[1])
	}
	if len(row) > 2 && strings.TrimSpace(row[2]) != "" {
		studentNo, err := strconv.Atoi(strings.TrimSpace(row[2]))
		if err != nil {
			return CreateRequest{}, fmt.Errorf("학생번호가 숫자가 아닙니다")
		}
		req.StudentNo = &studentNo
	}
	if len(row) > 3 {
		req.StudentPhone = strings.TrimSpace(row[3])
	}
	if len(row) > 4 {
		req.ParentName = strings.TrimSpace(row[4])
	}
	if len(row) > 5 {
		req.ParentPhone = strings.TrimSpace(row[5])
	}
	if len(row) > 6 {
		req.ParentRelationship = strings.TrimSpace(row[6])
	}
	return req, nil
}

func createStudent(tx *gorm.DB, class models.Classes, req CreateRequest) (StudentResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return StudentResponse{}, fmt.Errorf("학생 이름이 필요합니다")
	}

	parentName := strings.TrimSpace(req.ParentName)
	parentPhone := strings.TrimSpace(req.ParentPhone)
	if (parentName == "") != (parentPhone == "") {
		return StudentResponse{}, fmt.Errorf("보호자 이름과 연락처를 함께 입력해주세요")
	}

	var parentID *uint
	var relationship string
	if parentName != "" {
		var parent models.Parents
		err := tx.Where("parent_name = ? AND parent_phone = ?", parentName, parentPhone).First(&parent).Error
		if err == gorm.ErrRecordNotFound {
			parent = models.Parents{ParentName: parentName, ParentPhone: parentPhone}
			if err := tx.Create(&parent).Error; err != nil {
				return StudentResponse{}, err
			}
		} else if err != nil {
			return StudentResponse{}, err
		}
		parentID = &parent.IDX
		relationship = strings.TrimSpace(req.ParentRelationship)
		if relationship == "" {
			relationship = "보호자"
		}
	}

	student := models.Students{Name: name, Gender: strings.TrimSpace(req.Gender), StudentPhone: strings.TrimSpace(req.StudentPhone), ParentID: parentID}
	if err := tx.Create(&student).Error; err != nil {
		return StudentResponse{}, err
	}

	var enrollmentCount int64
	if err := tx.Model(&models.StudentInfo{}).Where("class_id = ?", class.IDX).Count(&enrollmentCount).Error; err != nil {
		return StudentResponse{}, err
	}
	classID := class.IDX
	info := models.StudentInfo{StudentID: student.IDX, ClassID: &classID, EnrollmentOrder: int(enrollmentCount) + 1, Year: class.Year, Semester: class.Semester, Grade: class.Grade, Class: 0, StudentNo: req.StudentNo}
	if err := tx.Create(&info).Error; err != nil {
		return StudentResponse{}, err
	}

	if parentID != nil {
		link := models.StudentParents{StudentID: student.IDX, ParentID: *parentID, Relationship: relationship, IsPrimary: true}
		if err := tx.Create(&link).Error; err != nil {
			return StudentResponse{}, err
		}
	}

	return StudentResponse{ID: student.IDX, Name: student.Name, Gender: student.Gender, StudentPhone: student.StudentPhone, StudentNo: info.StudentNo, ParentName: parentName, ParentPhone: parentPhone, ParentRelationship: relationship}, nil
}
