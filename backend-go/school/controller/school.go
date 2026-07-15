package controller

import (
	"encoding/json"
	"fmt"
	"jump-rope-hist/config"
	"jump-rope-hist/models"
	"jump-rope-hist/utils"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	neisProvider       = "NEIS"
	defaultOfficeCode  = "B10"
	defaultImportSize  = 100
	defaultMaxPage     = 100
	neisRequestTimeout = 12 * time.Second
)

type CreateRequest struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address"`
}

type UpdateRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type AddMySchoolRequest struct {
	SchoolID uint `json:"school_id" binding:"required"`
}

type SchoolLevelSettingsRequest struct {
	SchoolLevels []string `json:"school_levels"`
}

type SearchCandidate struct {
	Provider    string `json:"provider"`
	SchoolCode  string `json:"school_code"`
	OfficeCode  string `json:"office_code"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	SchoolLevel string `json:"school_level"`
	OfficeName  string `json:"office_name"`
}

type ImportResult struct {
	OfficeCode string `json:"office_code"`
	Created    int    `json:"created"`
	Updated    int    `json:"updated"`
	Total      int    `json:"total"`
	Pages      int    `json:"pages"`
}

type neisSchoolInfoResponse struct {
	SchoolInfo []struct {
		Row []neisSchoolRow `json:"row"`
	} `json:"schoolInfo"`
}

type neisSchoolRow struct {
	OfficeCode         string `json:"ATPT_OFCDC_SC_CODE"`
	OfficeName         string `json:"ATPT_OFCDC_SC_NM"`
	SchoolCode         string `json:"SD_SCHUL_CODE"`
	Name               string `json:"SCHUL_NM"`
	LocationName       string `json:"LCTN_SC_NM"`
	DistrictOfficeName string `json:"JU_ORG_NM"`
	FoundationType     string `json:"FOND_SC_NM"`
	PostalCode         string `json:"ORG_RDNZC"`
	Address            string `json:"ORG_RDNMA"`
	AddressMore        string `json:"ORG_RDNDA"`
	SchoolLevel        string `json:"SCHUL_KND_SC_NM"`
	Phone              string `json:"ORG_TELNO"`
	Homepage           string `json:"HMPG_ADRES"`
	LoadedAt           string `json:"LOAD_DTM"`
}

// Search queries NEIS directly. It remains useful to administrators before an import.
func Search(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	if len([]rune(keyword)) < 2 {
		utils.BadRequest(c, "Search keyword must be at least two characters.")
		return
	}

	rows, err := fetchNEISSchools(keyword, "", 1, 10)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	candidates := make([]SearchCandidate, 0, len(rows))
	for _, row := range rows {
		candidates = append(candidates, candidateFromNEIS(row))
	}

	utils.OK(c, "School search succeeded.", candidates)
}

// ImportNEIS imports all schools for an education office. Seoul is B10.
// POST /api/v1/schools/import-neis?office_code=B10
func ImportNEIS(c *gin.Context) {
	officeCode := strings.TrimSpace(c.DefaultQuery("office_code", defaultOfficeCode))
	if officeCode == "" {
		officeCode = defaultOfficeCode
	}

	maxPages := defaultMaxPage
	if rawMaxPages := strings.TrimSpace(c.Query("max_pages")); rawMaxPages != "" {
		parsed, err := strconv.Atoi(rawMaxPages)
		if err != nil || parsed < 1 {
			utils.BadRequest(c, "max_pages must be a positive number.")
			return
		}
		maxPages = parsed
	}

	result := ImportResult{OfficeCode: officeCode}
	for page := 1; page <= maxPages; page++ {
		rows, err := fetchNEISSchools("", officeCode, page, defaultImportSize)
		if err != nil {
			utils.InternalError(c, err.Error())
			return
		}
		if len(rows) == 0 {
			break
		}

		result.Pages = page
		for _, row := range rows {
			created, err := upsertNEISSchool(row)
			if err != nil {
				utils.InternalError(c, "Failed to import school data.")
				return
			}
			if created {
				result.Created++
			} else {
				result.Updated++
			}
			result.Total++
		}
	}

	utils.OK(c, "NEIS school import succeeded.", result)
}

func Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "School name is required.")
		return
	}

	school := models.Schools{Name: req.Name, Address: req.Address}
	if err := config.DB.Create(&school).Error; err != nil {
		utils.InternalError(c, "Failed to create school.")
		return
	}

	utils.Created(c, "School created.", school)
}

// GetAll returns catalog schools. A keyword limits results to 50 matches.
func GetAll(c *gin.Context) {
	var schools []models.Schools
	query := config.DB.Order("name ASC")
	query = query.Where("school_level IN ? OR school_level = ''", schoolLevelsForCurrentUser(c))
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR address LIKE ?", like, like).Limit(50)
	}
	if err := query.Find(&schools).Error; err != nil {
		utils.InternalError(c, "Failed to retrieve schools.")
		return
	}

	utils.OK(c, "Schools retrieved.", schools)
}

// GetMySchools returns catalog schools selected by the authenticated user.
func GetMySchools(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		utils.Unauthorized(c, "User information is unavailable.")
		return
	}

	var schools []models.Schools
	if err := config.DB.
		Joins("JOIN user_schools ON user_schools.school_id = schools.idx").
		Where("user_schools.user_id = ?", userID).
		Where("schools.school_level IN ? OR schools.school_level = ''", schoolLevelsForCurrentUser(c)).
		Order("schools.name ASC").
		Find(&schools).Error; err != nil {
		utils.InternalError(c, "Failed to retrieve my schools.")
		return
	}

	utils.OK(c, "My schools retrieved.", schools)
}

// GetSchoolLevelSettings returns the school levels visible to the current user.
func GetSchoolLevelSettings(c *gin.Context) {
	utils.OK(c, "School level settings retrieved.", gin.H{"school_levels": schoolLevelsForCurrentUser(c)})
}

// UpdateSchoolLevelSettings changes the school levels visible in school lists.
func UpdateSchoolLevelSettings(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		utils.Unauthorized(c, "User information is unavailable.")
		return
	}
	var req SchoolLevelSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "school_levels is required.")
		return
	}
	allowed := map[string]bool{"초등학교": true, "중학교": true, "고등학교": true}
	levels := make([]string, 0, len(req.SchoolLevels))
	seen := map[string]bool{}
	for _, level := range req.SchoolLevels {
		if !allowed[level] {
			utils.BadRequest(c, "Invalid school level.")
			return
		}
		if !seen[level] {
			levels, seen[level] = append(levels, level), true
		}
	}
	if len(levels) == 0 {
		utils.BadRequest(c, "학교급을 하나 이상 선택해주세요.")
		return
	}
	if err := config.DB.Model(&models.Users{}).Where("idx = ?", userID).Update("school_levels", strings.Join(levels, ",")).Error; err != nil {
		utils.InternalError(c, "Failed to update school level settings.")
		return
	}
	utils.OK(c, "School level settings updated.", gin.H{"school_levels": levels})
}

func schoolLevelsForCurrentUser(c *gin.Context) []string {
	defaultLevels := []string{"초등학교", "중학교", "고등학교"}
	userID, ok := currentUserID(c)
	if !ok {
		return defaultLevels
	}
	var user models.Users
	if err := config.DB.Select("school_levels").First(&user, userID).Error; err != nil || strings.TrimSpace(user.SchoolLevels) == "" {
		return defaultLevels
	}
	return strings.Split(user.SchoolLevels, ",")
}

// AddMySchool associates an existing catalog school with the authenticated user.
func AddMySchool(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		utils.Unauthorized(c, "User information is unavailable.")
		return
	}

	var req AddMySchoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "school_id is required.")
		return
	}

	var school models.Schools
	if err := config.DB.First(&school, req.SchoolID).Error; err != nil {
		utils.NotFound(c, "School not found.")
		return
	}

	var link models.UserSchools
	err := config.DB.Where("user_id = ? AND school_id = ?", userID, req.SchoolID).First(&link).Error
	if err == nil {
		utils.OK(c, "School is already in my schools.", school)
		return
	}
	if err != gorm.ErrRecordNotFound {
		utils.InternalError(c, "Failed to retrieve my schools.")
		return
	}

	link = models.UserSchools{UserID: userID, SchoolID: req.SchoolID}
	if err := config.DB.Create(&link).Error; err != nil {
		utils.InternalError(c, "Failed to add my school.")
		return
	}

	utils.Created(c, "School added to my schools.", school)
}

func GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid school ID.")
		return
	}

	var school models.Schools
	if err := config.DB.First(&school, id).Error; err != nil {
		utils.NotFound(c, "School not found.")
		return
	}

	utils.OK(c, "School retrieved.", school)
}

func Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid school ID.")
		return
	}

	var school models.Schools
	if err := config.DB.First(&school, id).Error; err != nil {
		utils.NotFound(c, "School not found.")
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request.")
		return
	}
	if req.Name != "" {
		school.Name = req.Name
	}
	if req.Address != "" {
		school.Address = req.Address
	}
	if err := config.DB.Save(&school).Error; err != nil {
		utils.InternalError(c, "Failed to update school.")
		return
	}

	utils.OK(c, "School updated.", school)
}

func Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid school ID.")
		return
	}

	result := config.DB.Delete(&models.Schools{}, id)
	if result.RowsAffected == 0 {
		utils.NotFound(c, "School not found.")
		return
	}
	if result.Error != nil {
		utils.InternalError(c, "Failed to delete school.")
		return
	}

	utils.OK(c, "School deleted.", nil)
}

func fetchNEISSchools(keyword string, officeCode string, page int, size int) ([]neisSchoolRow, error) {
	apiKey := strings.TrimSpace(os.Getenv("NEIS_API_KEY"))
	if apiKey == "" {
		return nil, fmt.Errorf("NEIS_API_KEY is not configured")
	}

	values := url.Values{
		"KEY":    {apiKey},
		"Type":   {"json"},
		"pIndex": {strconv.Itoa(page)},
		"pSize":  {strconv.Itoa(size)},
	}
	if keyword != "" {
		values.Set("SCHUL_NM", keyword)
	}
	if officeCode != "" {
		values.Set("ATPT_OFCDC_SC_CODE", officeCode)
	}

	requestURL := "https://open.neis.go.kr/hub/schoolInfo?" + values.Encode()
	client := &http.Client{Timeout: neisRequestTimeout}
	resp, err := client.Get(requestURL)
	if err != nil {
		return nil, fmt.Errorf("NEIS school API request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NEIS school API returned an error")
	}

	var neisResp neisSchoolInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&neisResp); err != nil {
		return nil, fmt.Errorf("failed to process NEIS school API response")
	}
	if len(neisResp.SchoolInfo) < 2 {
		return []neisSchoolRow{}, nil
	}
	return neisResp.SchoolInfo[1].Row, nil
}

func candidateFromNEIS(row neisSchoolRow) SearchCandidate {
	return SearchCandidate{
		Provider: neisProvider, SchoolCode: row.SchoolCode, OfficeCode: row.OfficeCode,
		Name: row.Name, Address: addressFromNEIS(row), SchoolLevel: row.SchoolLevel, OfficeName: row.OfficeName,
	}
}

func upsertNEISSchool(row neisSchoolRow) (bool, error) {
	var school models.Schools
	err := config.DB.Where(
		"external_provider = ? AND external_office_code = ? AND external_school_code = ?",
		neisProvider, row.OfficeCode, row.SchoolCode,
	).First(&school).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return false, err
	}
	if err == gorm.ErrRecordNotFound {
		school = models.Schools{ExternalProvider: neisProvider, ExternalOfficeCode: row.OfficeCode, ExternalSchoolCode: row.SchoolCode}
	}
	school.Name = row.Name
	school.Address = addressFromNEIS(row)
	school.OfficeName = row.OfficeName
	school.SchoolLevel = row.SchoolLevel
	school.LocationName = row.LocationName
	school.DistrictOfficeName = row.DistrictOfficeName
	school.FoundationType = row.FoundationType
	school.PostalCode = strings.TrimSpace(row.PostalCode)
	school.AddressDetail = strings.TrimSpace(row.AddressMore)
	school.Phone = strings.TrimSpace(row.Phone)
	school.Homepage = strings.TrimSpace(row.Homepage)
	school.SourceLoadedAt = sourceLoadedAt(row.LoadedAt)
	if err == gorm.ErrRecordNotFound {
		return true, config.DB.Create(&school).Error
	}
	return false, config.DB.Save(&school).Error
}

func addressFromNEIS(row neisSchoolRow) string {
	address := strings.TrimSpace(row.Address)
	if detail := strings.TrimSpace(row.AddressMore); detail != "" {
		address = strings.TrimSpace(address + " " + detail)
	}
	return address
}

func sourceLoadedAt(value string) *time.Time {
	loadedAt, err := time.Parse("20060102", strings.TrimSpace(value))
	if err != nil {
		return nil
	}
	return &loadedAt
}

func currentUserID(c *gin.Context) (uint, bool) {
	value, exists := c.Get("userID")
	if !exists {
		return 0, false
	}
	userID, ok := value.(uint)
	return userID, ok && userID > 0
}
