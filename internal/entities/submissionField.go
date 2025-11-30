package entities

type SubmissionField struct {
    ID           int    `json:"id" gorm:"primaryKey"`
    SubmissionID int    `json:"submission_id" gorm:"index"`
	FieldID 	 int    `json:"field_id"`
    Value        string `json:"value"`
    Type         string `json:"type"`
}