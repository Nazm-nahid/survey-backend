package entities

type Submission struct {
    ID                int               `json:"id" gorm:"primaryKey"`
    SurveyID          int               `json:"survey_id" gorm:"index"`
    SubmittedBy       int               `json:"submitted_by"`
    User              User              `json:"user" gorm:"foreignKey:SubmittedBy;references:ID"`
    SubmissionFields  []SubmissionField `json:"submission_fields" gorm:"foreignKey:SubmissionID;constraint:OnDelete:CASCADE;"`
}