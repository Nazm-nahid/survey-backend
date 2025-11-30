package entities

import "gorm.io/datatypes"

type SurveyField struct {
    ID          int                  `json:"id" gorm:"primaryKey"`
    SurveyID    int                  `json:"survey_id"`
    LocalID     int                  `json:"local_id"`
    Title       string               `json:"title"`
    Description string               `json:"description"`
    Type        string               `json:"type"`
    Visibility  bool                 `json:"visibility"`
	IsRequired  bool                 `json:"is_required"`
    Conditions  datatypes.JSON       `json:"conditions" gorm:"type:jsonb"`
    Options     []SurveyFieldOption  `json:"options" gorm:"foreignKey:FieldID"`
	Submissions []SubmissionField    `json:"submissions" gorm:"foreignKey:FieldID"`
}