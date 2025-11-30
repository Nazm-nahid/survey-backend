package usecases

import "survey/surveys/repositories"

import "survey/internal/entities"

type SurveyUsecase interface {
    CreateSurvey(s entities.Survey) (entities.Survey, error)
	GetAllSurveys() ([]entities.Survey, error)
	UpdateSurvey(s entities.Survey) (entities.Survey, error)
	GetSurveyByID(id int) (entities.Survey, error)

	CreateSubmission(sub entities.Submission) (entities.Submission, error)
}

type surveyUsecase struct {
    surveyRepo repositories.SurveyRepository
}

func NewSurveyUsecase(repo repositories.SurveyRepository) SurveyUsecase {
    return &surveyUsecase{
        surveyRepo: repo,
    }
}

func (u *surveyUsecase) CreateSurvey(s entities.Survey) (entities.Survey, error) {
    return u.surveyRepo.CreateSurvey(s)
}

func (u *surveyUsecase) GetAllSurveys() ([]entities.Survey, error) {
	return u.surveyRepo.GetAll()
}

func (u *surveyUsecase) UpdateSurvey(s entities.Survey) (entities.Survey, error) {
    return u.surveyRepo.UpdateSurvey(s)
}

func (u *surveyUsecase) GetSurveyByID(id int) (entities.Survey, error) {
    return u.surveyRepo.GetByID(id)
}

func (u *surveyUsecase) CreateSubmission(sub entities.Submission) (entities.Submission, error) {
    return u.surveyRepo.CreateSubmission(sub)
}