package repositories

import (
    "errors"

    "survey/internal/entities"

    "gorm.io/gorm"
)

type SurveyRepository interface {
    CreateSurvey(s entities.Survey) (entities.Survey, error)
	GetAll() ([]entities.Survey, error)
	UpdateSurvey(s entities.Survey) (entities.Survey, error)
	GetByID(id int) (entities.Survey, error)

	CreateSubmission(sub entities.Submission) (entities.Submission, error)
}

type surveyRepository struct {
    db *gorm.DB
}

func NewSurveyRepository(db *gorm.DB) SurveyRepository {
    return &surveyRepository{
        db: db,
    }
}

func (r *surveyRepository) CreateSurvey(s entities.Survey) (entities.Survey, error) {
    tx := r.db.Begin()
    if tx.Error != nil {
        return s, tx.Error
    }

    // Create survey without associations to avoid GORM auto-inserting nested records in wrong order
    if err := tx.Omit("Fields").Create(&s).Error; err != nil {
        tx.Rollback()
        return s, err
    }

    // create fields (omitting options so fields get IDs first)
    for i := range s.Fields {
        s.Fields[i].SurveyID = s.ID
        if err := tx.Omit("Options").Create(&s.Fields[i]).Error; err != nil {
            tx.Rollback()
            return s, err
        }

        // now that field ID exists, create options
        for j := range s.Fields[i].Options {
            s.Fields[i].Options[j].FieldID = s.Fields[i].ID
            if err := tx.Create(&s.Fields[i].Options[j]).Error; err != nil {
                tx.Rollback()
                return s, err
            }
        }
    }
	if err := tx.Commit().Error; err != nil {
        return s, err
    }

    // reload with associations to return created structure
    if err := r.db.Preload("Fields.Options").First(&s, s.ID).Error; err != nil {
        return s, err
    }

    return s, nil
}

func (r *surveyRepository) GetAll() ([]entities.Survey, error) {
	var surveys []entities.Survey
	if err := r.db.Find(&surveys).Error; err != nil {
		return nil, err
	}
	return surveys, nil
}


func (r *surveyRepository) UpdateSurvey(s entities.Survey) (entities.Survey, error) {
    tx := r.db.Begin()
    if tx.Error != nil {
        return s, tx.Error
    }

    // ensure survey exists
    var existing entities.Survey
    if err := tx.First(&existing, s.ID).Error; err != nil {
        tx.Rollback()
        return s, err
    }

    // update basic survey fields
    if err := tx.Model(&existing).Updates(map[string]interface{}{
        "title":       s.Title,
        "description": s.Description,
        "is_live":     s.IsLive,
    }).Error; err != nil {
        tx.Rollback()
        return s, err
    }

    // delete child options and fields (simpler approach)
    if err := tx.Where("survey_id = ?", s.ID).Delete(&entities.SurveyFieldOption{}).Error; err != nil {
        tx.Rollback()
        return s, err
    }
    if err := tx.Where("survey_id = ?", s.ID).Delete(&entities.SurveyField{}).Error; err != nil {
        tx.Rollback()
        return s, err
    }

    // recreate fields and options from payload
    for i := range s.Fields {
        s.Fields[i].SurveyID = s.ID
        if err := tx.Create(&s.Fields[i]).Error; err != nil {
            tx.Rollback()
            return s, err
        }
        for j := range s.Fields[i].Options {
            s.Fields[i].Options[j].FieldID = s.Fields[i].ID
            if err := tx.Create(&s.Fields[i].Options[j]).Error; err != nil {
                tx.Rollback()
                return s, err
            }
        }
    }

    if err := tx.Commit().Error; err != nil {
        return s, err
    }

    // reload with associations
    if err := r.db.Preload("Fields.Options").First(&s, s.ID).Error; err != nil {
        return s, err
    }

    return s, nil
}

func (r *surveyRepository) GetByID(id int) (entities.Survey, error) {
    var s entities.Survey
    if err := r.db.Preload("Fields.Options").First(&s, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return s, err
        }
        return s, err
    }
    return s, nil
}

func (r *surveyRepository) CreateSubmission(sub entities.Submission) (entities.Submission, error) {
    tx := r.db.Begin()
    if tx.Error != nil {
        return sub, tx.Error
    }

    // ensure DB assigns new PK and avoid auto-creating nested SubmissionFields
    sub.ID = 0
    if err := tx.Omit("SubmissionFields").Create(&sub).Error; err != nil {
        tx.Rollback()
        return sub, err
    }

    // insert submission_fields referencing existing survey_fields
    for i := range sub.SubmissionFields {
        sub.SubmissionFields[i].SubmissionID = sub.ID
        sub.SubmissionFields[i].ID = 0
        if err := tx.Create(&sub.SubmissionFields[i]).Error; err != nil {
            tx.Rollback()
            return sub, err
        }
    }

    if err := tx.Commit().Error; err != nil {
        return sub, err
    }

    if err := r.db.Preload("SubmissionFields").First(&sub, sub.ID).Error; err != nil {
        return sub, err
    }
    return sub, nil
}


// optional helper: if repository wasn't initialized properly
var ErrNoDB = errors.New("database not initialized")