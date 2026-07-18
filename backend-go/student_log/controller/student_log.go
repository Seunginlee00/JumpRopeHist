package controller

import (
	"fmt"
	"strconv"
	"time"

	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const reportDateLayout = "2006-01-02"

type recordInput struct {
	StudentInfoID uint `json:"student_info_id" binding:"required"`
	IsPresent     bool `json:"is_present"`
	TypeCount     *int `json:"type_count"`
}

type saveBulkRequest struct {
	ClassID        uint          `json:"class_id" binding:"required"`
	ReportDate     string        `json:"report_date" binding:"required"`
	JumpRopeTypeID uint          `json:"jump_rope_type_id" binding:"required"`
	Records        []recordInput `json:"records"`
}

type attendanceRequest struct {
	ClassID    uint          `json:"class_id" binding:"required"`
	ReportDate string        `json:"report_date" binding:"required"`
	Records    []recordInput `json:"records"`
}

type recordResponse struct {
	StudentInfoID uint   `json:"student_info_id"`
	StudentID     uint   `json:"student_id"`
	StudentNo     *int   `json:"student_no,omitempty"`
	Name          string `json:"name"`
	IsPresent     bool   `json:"is_present"`
	TypeCount     *int   `json:"type_count,omitempty"`
}

type recordSheetResponse struct {
	ClassID        uint             `json:"class_id"`
	ReportDate     string           `json:"report_date"`
	JumpRopeTypeID uint             `json:"jump_rope_type_id"`
	Records        []recordResponse `json:"records"`
}

type studentRow struct {
	StudentInfoID uint   `gorm:"column:student_info_id"`
	StudentID     uint   `gorm:"column:student_id"`
	StudentNo     *int   `gorm:"column:student_no"`
	Name          string `gorm:"column:name"`
}

// GetSheet returns every student in a class with their record for one date and exercise type.
// GET /api/v1/student-logs?class_id=1&report_date=2026-07-18&jump_rope_type_id=1
func GetSheet(c *gin.Context) {
	classID, reportDate, jumpRopeTypeID, err := sheetParameters(c)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if err := ensureOwnedClass(c, classID); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}
	if err := ensureJumpRopeType(jumpRopeTypeID); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	sheet, err := buildSheet(classID, reportDate, jumpRopeTypeID)
	if err != nil {
		utils.InternalError(c, "학생 기록을 조회하지 못했습니다")
		return
	}
	utils.OK(c, "학생 기록 조회 성공", sheet)
}

// GetAttendance returns the attendance sheet for one class and date.
// GET /api/v1/attendances?class_id=1&report_date=2026-07-18
func GetAttendance(c *gin.Context) {
	classID, err := strconv.ParseUint(c.Query("class_id"), 10, 64)
	if err != nil || classID == 0 {
		utils.BadRequest(c, "class_id가 필요합니다")
		return
	}
	reportDate, err := parseReportDate(c.Query("report_date"))
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if err := ensureOwnedClass(c, uint(classID)); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}
	sheet, err := buildSheet(uint(classID), reportDate, 0)
	if err != nil {
		utils.InternalError(c, "출석 정보를 조회하지 못했습니다")
		return
	}
	utils.OK(c, "출석 정보 조회 성공", sheet)
}

// SaveAttendance saves the attendance state for every student in one class.
// PUT /api/v1/attendances/bulk
func SaveAttendance(c *gin.Context) {
	var req attendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}
	reportDate, err := parseReportDate(req.ReportDate)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if err := ensureOwnedClass(c, req.ClassID); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}
	studentIDs := make(map[uint]struct{}, len(req.Records))
	for _, record := range req.Records {
		if record.StudentInfoID == 0 {
			utils.BadRequest(c, "학생 정보가 필요합니다")
			return
		}
		if _, exists := studentIDs[record.StudentInfoID]; exists {
			utils.BadRequest(c, "같은 학생이 중복되었습니다")
			return
		}
		studentIDs[record.StudentInfoID] = struct{}{}
	}
	if err := ensureStudentsInClass(req.ClassID, studentIDs); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if err := config.DB.Transaction(func(tx *gorm.DB) error {
		for _, record := range req.Records {
			var attendance models.StudentAttendance
			err := tx.Where("class_id = ? AND student_info_id = ? AND report_date >= ? AND report_date < ?", req.ClassID, record.StudentInfoID, reportDate, reportDate.AddDate(0, 0, 1)).First(&attendance).Error
			if err == gorm.ErrRecordNotFound {
				if createErr := tx.Create(&models.StudentAttendance{ClassID: req.ClassID, StudentInfoID: record.StudentInfoID, ReportDate: reportDate, IsPresent: record.IsPresent}).Error; createErr != nil {
					return createErr
				}
				continue
			}
			if err != nil {
				return err
			}
			if err := tx.Model(&attendance).Update("is_present", record.IsPresent).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		utils.InternalError(c, "출석 정보를 저장하지 못했습니다")
		return
	}
	sheet, err := buildSheet(req.ClassID, reportDate, 0)
	if err != nil {
		utils.InternalError(c, "저장된 출석 정보를 조회하지 못했습니다")
		return
	}
	utils.OK(c, "출석 저장 성공", sheet)
}

// SaveBulk saves or clears records for the selected class, date, and exercise type.
// PUT /api/v1/student-logs/bulk
func SaveBulk(c *gin.Context) {
	var req saveBulkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "입력값이 올바르지 않습니다")
		return
	}
	reportDate, err := parseReportDate(req.ReportDate)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if err := ensureOwnedClass(c, req.ClassID); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}
	if err := ensureJumpRopeType(req.JumpRopeTypeID); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	studentIDs := make(map[uint]struct{}, len(req.Records))
	for _, record := range req.Records {
		if record.StudentInfoID == 0 {
			utils.BadRequest(c, "학생 정보가 필요합니다")
			return
		}
		if _, exists := studentIDs[record.StudentInfoID]; exists {
			utils.BadRequest(c, "같은 학생의 기록이 중복되었습니다")
			return
		}
		if record.TypeCount != nil && *record.TypeCount < 0 {
			utils.BadRequest(c, "횟수는 0 이상이어야 합니다")
			return
		}
		studentIDs[record.StudentInfoID] = struct{}{}
	}

	if err := ensureStudentsInClass(req.ClassID, studentIDs); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	if err := config.DB.Transaction(func(tx *gorm.DB) error {
		for _, record := range req.Records {
			var attendance models.StudentAttendance
			attendanceErr := tx.Where("class_id = ? AND student_info_id = ? AND report_date >= ? AND report_date < ?", req.ClassID, record.StudentInfoID, reportDate, reportDate.AddDate(0, 0, 1)).First(&attendance).Error
			if attendanceErr != nil && attendanceErr != gorm.ErrRecordNotFound {
				return attendanceErr
			}
			if attendanceErr == gorm.ErrRecordNotFound {
				attendance = models.StudentAttendance{ClassID: req.ClassID, StudentInfoID: record.StudentInfoID, ReportDate: reportDate, IsPresent: record.IsPresent}
				if createErr := tx.Create(&attendance).Error; createErr != nil {
					return createErr
				}
			} else if updateErr := tx.Model(&attendance).Update("is_present", record.IsPresent).Error; updateErr != nil {
				return updateErr
			}

			var existing models.StudentLog
			err := tx.Where("student_info_id = ? AND jump_rope_type_id = ? AND report_date >= ? AND report_date < ?", record.StudentInfoID, req.JumpRopeTypeID, reportDate, reportDate.AddDate(0, 0, 1)).First(&existing).Error
			if err != nil && err != gorm.ErrRecordNotFound {
				return err
			}

			if !record.IsPresent || record.TypeCount == nil {
				if err == nil {
					if deleteErr := tx.Delete(&existing).Error; deleteErr != nil {
						return deleteErr
					}
				}
				continue
			}

			if err == gorm.ErrRecordNotFound {
				newRecord := models.StudentLog{ReportDate: reportDate, JumpRopeTypeID: req.JumpRopeTypeID, StudentInfoID: record.StudentInfoID, TypeCount: *record.TypeCount}
				if createErr := tx.Create(&newRecord).Error; createErr != nil {
					return createErr
				}
				continue
			}
			if updateErr := tx.Model(&existing).Update("type_count", *record.TypeCount).Error; updateErr != nil {
				return updateErr
			}
		}
		return nil
	}); err != nil {
		utils.InternalError(c, "학생 기록을 저장하지 못했습니다")
		return
	}

	sheet, err := buildSheet(req.ClassID, reportDate, req.JumpRopeTypeID)
	if err != nil {
		utils.InternalError(c, "저장된 학생 기록을 조회하지 못했습니다")
		return
	}
	utils.OK(c, "학생 기록 저장 성공", sheet)
}

func sheetParameters(c *gin.Context) (uint, time.Time, uint, error) {
	classID, err := strconv.ParseUint(c.Query("class_id"), 10, 64)
	if err != nil || classID == 0 {
		return 0, time.Time{}, 0, fmt.Errorf("class_id가 필요합니다")
	}
	jumpRopeTypeID, err := strconv.ParseUint(c.Query("jump_rope_type_id"), 10, 64)
	if err != nil || jumpRopeTypeID == 0 {
		return 0, time.Time{}, 0, fmt.Errorf("jump_rope_type_id가 필요합니다")
	}
	reportDate, err := parseReportDate(c.Query("report_date"))
	if err != nil {
		return 0, time.Time{}, 0, err
	}
	return uint(classID), reportDate, uint(jumpRopeTypeID), nil
}

func parseReportDate(value string) (time.Time, error) {
	reportDate, err := time.Parse(reportDateLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("report_date는 YYYY-MM-DD 형식이어야 합니다")
	}
	return reportDate, nil
}

func ensureOwnedClass(c *gin.Context, classID uint) error {
	value, exists := c.Get("userID")
	if !exists {
		return fmt.Errorf("로그인이 필요합니다")
	}
	userID, ok := value.(uint)
	if !ok || userID == 0 {
		return fmt.Errorf("사용자 정보를 확인할 수 없습니다")
	}
	var class models.Classes
	if err := config.DB.Where("idx = ? AND user_id = ?", classID, userID).First(&class).Error; err != nil {
		return fmt.Errorf("내가 만든 반만 선택할 수 있습니다")
	}
	return nil
}

func ensureJumpRopeType(jumpRopeTypeID uint) error {
	var jumpRopeType models.JumpRopeType
	if err := config.DB.First(&jumpRopeType, jumpRopeTypeID).Error; err != nil {
		return fmt.Errorf("줄넘기 종목을 찾을 수 없습니다")
	}
	return nil
}

func ensureStudentsInClass(classID uint, studentIDs map[uint]struct{}) error {
	if len(studentIDs) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(studentIDs))
	for studentInfoID := range studentIDs {
		ids = append(ids, studentInfoID)
	}
	var count int64
	if err := config.DB.Model(&models.StudentInfo{}).Where("class_id = ? AND idx IN ?", classID, ids).Count(&count).Error; err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return fmt.Errorf("선택한 반에 속하지 않는 학생이 있습니다")
	}
	return nil
}

func buildSheet(classID uint, reportDate time.Time, jumpRopeTypeID uint) (recordSheetResponse, error) {
	var students []studentRow
	if err := config.DB.Table("student_infos").
		Select("student_infos.idx AS student_info_id, student_infos.student_id, student_infos.student_no, students.name").
		Joins("JOIN students ON students.idx = student_infos.student_id").
		Where("student_infos.class_id = ?", classID).
		Order("student_infos.student_no ASC NULLS LAST, student_infos.enrollment_order ASC").
		Find(&students).Error; err != nil {
		return recordSheetResponse{}, err
	}

	studentIDs := make([]uint, 0, len(students))
	for _, student := range students {
		studentIDs = append(studentIDs, student.StudentInfoID)
	}
	logs := make(map[uint]int, len(studentIDs))
	presence := make(map[uint]bool, len(studentIDs))
	if len(studentIDs) > 0 {
		var attendances []models.StudentAttendance
		if err := config.DB.Where("class_id = ? AND student_info_id IN ? AND report_date >= ? AND report_date < ?", classID, studentIDs, reportDate, reportDate.AddDate(0, 0, 1)).Find(&attendances).Error; err != nil {
			return recordSheetResponse{}, err
		}
		for _, attendance := range attendances {
			presence[attendance.StudentInfoID] = attendance.IsPresent
		}
		var savedLogs []models.StudentLog
		if err := config.DB.Where("student_info_id IN ? AND jump_rope_type_id = ? AND report_date >= ? AND report_date < ?", studentIDs, jumpRopeTypeID, reportDate, reportDate.AddDate(0, 0, 1)).Find(&savedLogs).Error; err != nil {
			return recordSheetResponse{}, err
		}
		for _, savedLog := range savedLogs {
			logs[savedLog.StudentInfoID] = savedLog.TypeCount
			if _, exists := presence[savedLog.StudentInfoID]; !exists {
				presence[savedLog.StudentInfoID] = true
			}
		}
	}

	records := make([]recordResponse, 0, len(students))
	for _, student := range students {
		record := recordResponse{StudentInfoID: student.StudentInfoID, StudentID: student.StudentID, StudentNo: student.StudentNo, Name: student.Name, IsPresent: presence[student.StudentInfoID]}
		if typeCount, exists := logs[student.StudentInfoID]; exists {
			record.TypeCount = &typeCount
		}
		records = append(records, record)
	}

	return recordSheetResponse{ClassID: classID, ReportDate: reportDate.Format(reportDateLayout), JumpRopeTypeID: jumpRopeTypeID, Records: records}, nil
}
