package entities

type Survey struct {
    ID          int           `json:"id" gorm:"primaryKey"`
    Title       string        `json:"title"`
    Description string        `json:"description"`
    IsLive      bool          `json:"is_live"`
    CreatedBy   int           `json:"created_by"`
	User User `json:"user" gorm:"foreignKey:CreatedBy;references:ID"`
    Fields      []SurveyField `json:"fields" gorm:"foreignKey:SurveyID"`
	Submissions      []Submission `json:"submissions" gorm:"foreignKey:SurveyID"`
}