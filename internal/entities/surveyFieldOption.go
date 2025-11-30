package entities

type SurveyFieldOption struct {
    ID      int    `json:"id" gorm:"primaryKey"`
    FieldID int    `json:"field_id"`
    Title   string `json:"title"`
    Value   int    `json:"value"`
}