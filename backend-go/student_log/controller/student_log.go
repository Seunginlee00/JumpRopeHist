package controller

import (
	"fmt"
	"sort"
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

type statisticsParameters struct {
	ClassID        uint
	JumpRopeTypeID uint
	StartDate      time.Time
	EndDate        time.Time
}

type statisticsStudentResponse struct {
	StudentInfoID uint     `json:"student_info_id"`
	StudentNo     *int     `json:"student_no,omitempty"`
	Name          string   `json:"name"`
	BestCount     *int     `json:"best_count,omitempty"`
	AverageCount  *float64 `json:"average_count,omitempty"`
	LatestCount   *int     `json:"latest_count,omitempty"`
	ChangeCount   *int     `json:"change_count,omitempty"`
	RecordCount   int      `json:"record_count"`
}

type statisticsTrendPoint struct {
	Date         string  `json:"date"`
	AverageCount float64 `json:"average_count"`
	RecordCount  int     `json:"record_count"`
	StudentCount int     `json:"student_count"`
	TypeCount    *int    `json:"type_count,omitempty"`
}

type classStatisticsResponse struct {
	ClassID          uint                        `json:"class_id"`
	JumpRopeTypeID   uint                        `json:"jump_rope_type_id"`
	StartDate        string                      `json:"start_date"`
	EndDate          string                      `json:"end_date"`
	AverageCount     *float64                    `json:"average_count,omitempty"`
	HighestCount     *int                        `json:"highest_count,omitempty"`
	RecordedStudents int                         `json:"recorded_students"`
	TotalStudents    int                         `json:"total_students"`
	Trend            []statisticsTrendPoint      `json:"trend"`
	Students         []statisticsStudentResponse `json:"students"`
}

type studentStatisticsResponse struct {
	ClassID        uint                      `json:"class_id"`
	JumpRopeTypeID uint                      `json:"jump_rope_type_id"`
	StartDate      string                    `json:"start_date"`
	EndDate        string                    `json:"end_date"`
	Student        statisticsStudentResponse `json:"student"`
	Trend          []statisticsTrendPoint    `json:"trend"`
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

// GetClassStatistics returns period statistics for every student in one class.
// GET /api/v1/statistics/class?class_id=1&jump_rope_type_id=1&start_date=2026-07-01&end_date=2026-07-31
func GetClassStatistics(c *gin.Context) {
	params, err := parseStatisticsParameters(c)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if err := ensureOwnedClass(c, params.ClassID); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}
	if err := ensureJumpRopeType(params.JumpRopeTypeID); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	students, logs, err := statisticsData(params)
	if err != nil {
		utils.InternalError(c, "반 통계를 조회하지 못했습니다")
		return
	}
	utils.OK(c, "반 통계 조회 성공", buildClassStatistics(params, students, logs))
}

// GetStudentStatistics returns period statistics for one student in a class.
// GET /api/v1/statistics/student?class_id=1&student_info_id=1&jump_rope_type_id=1&start_date=2026-07-01&end_date=2026-07-31
func GetStudentStatistics(c *gin.Context) {
	params, err := parseStatisticsParameters(c)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	studentInfoID, err := parsePositiveUint(c.Query("student_info_id"), "student_info_id가 필요합니다")
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if err := ensureOwnedClass(c, params.ClassID); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}
	if err := ensureJumpRopeType(params.JumpRopeTypeID); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	students, logs, err := statisticsData(params)
	if err != nil {
		utils.InternalError(c, "학생 통계를 조회하지 못했습니다")
		return
	}
	var target *studentRow
	for index := range students {
		if students[index].StudentInfoID == studentInfoID {
			target = &students[index]
			break
		}
	}
	if target == nil {
		utils.NotFound(c, "선택한 반에 속한 학생을 찾을 수 없습니다")
		return
	}

	studentLogs := make([]models.StudentLog, 0)
	for _, log := range logs {
		if log.StudentInfoID == studentInfoID {
			studentLogs = append(studentLogs, log)
		}
	}
	utils.OK(c, "학생 통계 조회 성공", studentStatisticsResponse{
		ClassID: params.ClassID, JumpRopeTypeID: params.JumpRopeTypeID,
		StartDate: params.StartDate.Format(reportDateLayout), EndDate: params.EndDate.Format(reportDateLayout),
		Student: buildStatisticsStudent(*target, studentLogs), Trend: buildStudentTrend(studentLogs),
	})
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

func parseStatisticsParameters(c *gin.Context) (statisticsParameters, error) {
	classID, err := parsePositiveUint(c.Query("class_id"), "class_id가 필요합니다")
	if err != nil {
		return statisticsParameters{}, err
	}
	jumpRopeTypeID, err := parsePositiveUint(c.Query("jump_rope_type_id"), "jump_rope_type_id가 필요합니다")
	if err != nil {
		return statisticsParameters{}, err
	}
	startDate, err := parseReportDate(c.Query("start_date"))
	if err != nil {
		return statisticsParameters{}, fmt.Errorf("시작 날짜: %w", err)
	}
	endDate, err := parseReportDate(c.Query("end_date"))
	if err != nil {
		return statisticsParameters{}, fmt.Errorf("종료 날짜: %w", err)
	}
	if endDate.Before(startDate) {
		return statisticsParameters{}, fmt.Errorf("종료 날짜는 시작 날짜보다 빠를 수 없습니다")
	}
	return statisticsParameters{ClassID: classID, JumpRopeTypeID: jumpRopeTypeID, StartDate: startDate, EndDate: endDate}, nil
}

func parsePositiveUint(value string, requiredMessage string) (uint, error) {
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil || parsed == 0 {
		return 0, fmt.Errorf("%s", requiredMessage)
	}
	return uint(parsed), nil
}

func statisticsData(params statisticsParameters) ([]studentRow, []models.StudentLog, error) {
	var students []studentRow
	if err := config.DB.Table("student_infos").
		Select("student_infos.idx AS student_info_id, student_infos.student_id, student_infos.student_no, students.name").
		Joins("JOIN students ON students.idx = student_infos.student_id").
		Where("student_infos.class_id = ?", params.ClassID).
		Order("student_infos.student_no ASC NULLS LAST, student_infos.enrollment_order ASC").
		Find(&students).Error; err != nil {
		return nil, nil, err
	}
	if len(students) == 0 {
		return students, []models.StudentLog{}, nil
	}
	studentInfoIDs := make([]uint, 0, len(students))
	for _, student := range students {
		studentInfoIDs = append(studentInfoIDs, student.StudentInfoID)
	}
	var logs []models.StudentLog
	if err := config.DB.Where("student_info_id IN ? AND jump_rope_type_id = ? AND report_date >= ? AND report_date < ?", studentInfoIDs, params.JumpRopeTypeID, params.StartDate, params.EndDate.AddDate(0, 0, 1)).
		Order("report_date ASC, idx ASC").Find(&logs).Error; err != nil {
		return nil, nil, err
	}
	return students, logs, nil
}

func buildClassStatistics(params statisticsParameters, students []studentRow, logs []models.StudentLog) classStatisticsResponse {
	logsByStudent := make(map[uint][]models.StudentLog, len(students))
	for _, log := range logs {
		logsByStudent[log.StudentInfoID] = append(logsByStudent[log.StudentInfoID], log)
	}
	response := classStatisticsResponse{
		ClassID: params.ClassID, JumpRopeTypeID: params.JumpRopeTypeID,
		StartDate: params.StartDate.Format(reportDateLayout), EndDate: params.EndDate.Format(reportDateLayout),
		TotalStudents: len(students), Trend: buildClassTrend(logs), Students: make([]statisticsStudentResponse, 0, len(students)),
	}
	if len(logs) > 0 {
		total := 0
		highest := logs[0].TypeCount
		for _, log := range logs {
			total += log.TypeCount
			if log.TypeCount > highest {
				highest = log.TypeCount
			}
		}
		average := float64(total) / float64(len(logs))
		response.AverageCount = &average
		response.HighestCount = &highest
	}
	for _, student := range students {
		studentStatistics := buildStatisticsStudent(student, logsByStudent[student.StudentInfoID])
		if studentStatistics.RecordCount > 0 {
			response.RecordedStudents++
		}
		response.Students = append(response.Students, studentStatistics)
	}
	return response
}

func buildStatisticsStudent(student studentRow, logs []models.StudentLog) statisticsStudentResponse {
	response := statisticsStudentResponse{StudentInfoID: student.StudentInfoID, StudentNo: student.StudentNo, Name: student.Name, RecordCount: len(logs)}
	if len(logs) == 0 {
		return response
	}
	sort.Slice(logs, func(i, j int) bool { return logs[i].ReportDate.Before(logs[j].ReportDate) })
	total := 0
	best := logs[0].TypeCount
	for _, log := range logs {
		total += log.TypeCount
		if log.TypeCount > best {
			best = log.TypeCount
		}
	}
	average := float64(total) / float64(len(logs))
	latest := logs[len(logs)-1].TypeCount
	change := latest - logs[0].TypeCount
	response.BestCount = &best
	response.AverageCount = &average
	response.LatestCount = &latest
	response.ChangeCount = &change
	return response
}

func buildClassTrend(logs []models.StudentLog) []statisticsTrendPoint {
	byDate := make(map[string][]models.StudentLog)
	for _, log := range logs {
		date := log.ReportDate.Format(reportDateLayout)
		byDate[date] = append(byDate[date], log)
	}
	dates := make([]string, 0, len(byDate))
	for date := range byDate {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	trend := make([]statisticsTrendPoint, 0, len(dates))
	for _, date := range dates {
		dayLogs := byDate[date]
		total := 0
		studentIDs := make(map[uint]struct{}, len(dayLogs))
		for _, log := range dayLogs {
			total += log.TypeCount
			studentIDs[log.StudentInfoID] = struct{}{}
		}
		trend = append(trend, statisticsTrendPoint{Date: date, AverageCount: float64(total) / float64(len(dayLogs)), RecordCount: len(dayLogs), StudentCount: len(studentIDs)})
	}
	return trend
}

func buildStudentTrend(logs []models.StudentLog) []statisticsTrendPoint {
	sort.Slice(logs, func(i, j int) bool { return logs[i].ReportDate.Before(logs[j].ReportDate) })
	trend := make([]statisticsTrendPoint, 0, len(logs))
	for _, log := range logs {
		count := log.TypeCount
		trend = append(trend, statisticsTrendPoint{Date: log.ReportDate.Format(reportDateLayout), AverageCount: float64(count), RecordCount: 1, StudentCount: 1, TypeCount: &count})
	}
	return trend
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
