package models

import "time"

// Schools stores the shared school catalog imported from NEIS.
type Schools struct {
	IDX uint `json:"idx" gorm:"primaryKey;column:idx"`
	BaseModel
	Name               string     `json:"name" gorm:"not null"`
	Address            string     `json:"address"`
	ExternalProvider   string     `json:"external_provider" gorm:"index:idx_schools_external_identity"`
	ExternalSchoolCode string     `json:"external_school_code" gorm:"index:idx_schools_external_identity"`
	ExternalOfficeCode string     `json:"external_office_code" gorm:"index:idx_schools_external_identity"`
	OfficeName         string     `json:"office_name"`
	SchoolLevel        string     `json:"school_level"`
	LocationName       string     `json:"location_name"`
	DistrictOfficeName string     `json:"district_office_name"`
	FoundationType     string     `json:"foundation_type"`
	PostalCode         string     `json:"postal_code"`
	AddressDetail      string     `json:"address_detail"`
	Phone              string     `json:"phone"`
	Homepage           string     `json:"homepage"`
	SourceLoadedAt     *time.Time `json:"source_loaded_at"`
}
