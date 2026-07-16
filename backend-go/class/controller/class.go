package controller

import (
	"fmt"
	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type CreateRequest struct {
	SchoolID  uint   `json:"school_id" binding:"required"`
	ClassName string `json:"class_name"`
	Grade     int    `json:"grade" binding:"required"`
	Year      string `json:"year" binding:"required"`
	Semester  string `json:"semester" binding:"required"`
}

type UpdateRequest struct {
	SchoolID  *uint  `json:"school_id"`
	ClassName string `json:"class_name"`
	Grade     *int   `json:"grade"`
	Year      string `json:"year"`
	Semester  string `json:"semester"`
}

// ClassResponse adds the current enrollment count to the class data consumed by the client.
type ClassResponse struct {
	models.Classes
	StudentCount int64 `json:"student_count"`
}

type classStudentCount struct {
	ClassID      uint  `gorm:"column:class_id"`
	StudentCount int64 `gorm:"column:student_count"`
}

// Create creates a class only under a school selected by the current user.
func Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		utils.Unauthorized(c, "User information is unavailable.")
		return
	}

	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "school_id, grade, year, and semester are required.")
		return
	}

	owned, err := userOwnsSchool(userID, req.SchoolID)
	if err != nil {
		utils.InternalError(c, "Failed to verify school ownership.")
		return
	}
	if !owned {
		utils.Forbidden(c, "Classes can only be created under my schools.")
		return
	}

	className := strings.TrimSpace(req.ClassName)
	if className == "" {
		className, err = nextAutomaticClassName(userID, req.SchoolID, req.Grade)
		if err != nil {
			utils.InternalError(c, "Failed to generate class name.")
			return
		}
	}

	class := models.Classes{
		UserID: userID, SchoolID: req.SchoolID, ClassName: className,
		Grade: req.Grade, Year: req.Year, Semester: req.Semester,
	}
	if err := config.DB.Create(&class).Error; err != nil {
		utils.InternalError(c, "Failed to create class.")
		return
	}

	utils.Created(c, "Class created.", class)
}

// nextAutomaticClassName finds the first unused alphabetic class label for a school and grade.
func nextAutomaticClassName(userID, schoolID uint, grade int) (string, error) {
	var school models.Schools
	if err := config.DB.First(&school, schoolID).Error; err != nil {
		return "", err
	}

	prefix := fmt.Sprintf("%s %d학년 ", school.Name, grade)
	var existingNames []string
	if err := config.DB.Model(&models.Classes{}).
		Where("user_id = ? AND school_id = ? AND grade = ?", userID, schoolID, grade).
		Pluck("class_name", &existingNames).Error; err != nil {
		return "", err
	}

	usedNames := make(map[string]struct{}, len(existingNames))
	for _, name := range existingNames {
		usedNames[name] = struct{}{}
	}

	for index := 0; ; index++ {
		candidate := fmt.Sprintf("%s%s반", prefix, alphabeticClassLabel(index))
		if _, exists := usedNames[candidate]; !exists {
			return candidate, nil
		}
	}
}

// alphabeticClassLabel returns A through Z, then AA, AB, and so on.
func alphabeticClassLabel(index int) string {
	index++
	var label []byte
	for index > 0 {
		index--
		label = append([]byte{byte('A' + index%26)}, label...)
		index /= 26
	}
	return string(label)
}

func GetAll(c *gin.Context) {
	userID, _ := c.Get("userID")
	var classes []models.Classes
	if err := config.DB.Where("user_id = ?", userID.(uint)).Find(&classes).Error; err != nil {
		utils.InternalError(c, "Failed to retrieve classes.")
		return
	}

	classIDs := make([]uint, 0, len(classes))
	for _, class := range classes {
		classIDs = append(classIDs, class.IDX)
	}

	studentCounts := make(map[uint]int64, len(classes))
	if len(classIDs) > 0 {
		var counts []classStudentCount
		if err := config.DB.Model(&models.StudentInfo{}).
			Select("class_id, COUNT(*) AS student_count").
			Where("class_id IN ?", classIDs).
			Group("class_id").
			Scan(&counts).Error; err != nil {
			utils.InternalError(c, "Failed to retrieve student counts.")
			return
		}
		for _, count := range counts {
			studentCounts[count.ClassID] = count.StudentCount
		}
	}

	response := make([]ClassResponse, 0, len(classes))
	for _, class := range classes {
		response = append(response, ClassResponse{
			Classes:      class,
			StudentCount: studentCounts[class.IDX],
		})
	}

	utils.OK(c, "Classes retrieved.", response)
}

func GetByID(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid class ID.")
		return
	}

	var class models.Classes
	if err := config.DB.Where("idx = ? AND user_id = ?", id, userID.(uint)).First(&class).Error; err != nil {
		utils.NotFound(c, "Class not found.")
		return
	}
	utils.OK(c, "Class retrieved.", class)
}

func Update(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid class ID.")
		return
	}

	var class models.Classes
	if err := config.DB.Where("idx = ? AND user_id = ?", id, userID.(uint)).First(&class).Error; err != nil {
		utils.NotFound(c, "Class not found.")
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request.")
		return
	}
	if req.SchoolID != nil {
		owned, err := userOwnsSchool(userID.(uint), *req.SchoolID)
		if err != nil {
			utils.InternalError(c, "Failed to verify school ownership.")
			return
		}
		if !owned {
			utils.Forbidden(c, "Classes can only be assigned to my schools.")
			return
		}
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
		utils.InternalError(c, "Failed to update class.")
		return
	}
	utils.OK(c, "Class updated.", class)
}

func Delete(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid class ID.")
		return
	}

	result := config.DB.Where("idx = ? AND user_id = ?", id, userID.(uint)).Delete(&models.Classes{})
	if result.RowsAffected == 0 {
		utils.NotFound(c, "Class not found.")
		return
	}
	if result.Error != nil {
		utils.InternalError(c, "Failed to delete class.")
		return
	}
	utils.OK(c, "Class deleted.", nil)
}

func currentUserID(c *gin.Context) (uint, bool) {
	value, exists := c.Get("userID")
	if !exists {
		return 0, false
	}
	userID, ok := value.(uint)
	return userID, ok && userID > 0
}

func userOwnsSchool(userID uint, schoolID uint) (bool, error) {
	var count int64
	err := config.DB.Model(&models.UserSchools{}).
		Where("user_id = ? AND school_id = ?", userID, schoolID).
		Count(&count).Error
	return count > 0, err
}
