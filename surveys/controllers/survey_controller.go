package controllers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "survey/internal/entities"
    "survey/surveys/usecases"

	"survey/middlewares"

    "github.com/go-chi/chi/v5"
)

// SurveyController handles survey endpoints.
type SurveyController struct {
    usecase usecases.SurveyUsecase
}

func NewSurveyController(uc usecases.SurveyUsecase) *SurveyController {
    return &SurveyController{
        usecase: uc,
    }
}

// createSurveys expects a JSON body like:
// {
//   "title": "...",
//   "isLive": true,
//   "fields": [
//     {
//       "local_id": 1,
//       "title": "...",
//       "description": "...",
//       "type": "select",
//       "visibility": true,
//       "conditions": [
//         "if @value == 5 visible -> 3,4,5",
//         "if @value == 6 visible -> 5,6"
//       ],
//       "options": [
//         {"title": "opt1", "value": 1},
//         {"title": "opt2", "value": 2}
//       ]
//     }
//   ]
// }
func (c *SurveyController) CreateSurveys(w http.ResponseWriter, r *http.Request) {
    var req entities.Survey
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
        return
    }
    // Optionally set CreatedBy from context here if you expose a context key for it.
    created, err := c.usecase.CreateSurvey(req)
    if err != nil {
        http.Error(w, "failed to create survey: "+err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(created)
}

func (c *SurveyController) GetAllSurveys(w http.ResponseWriter, r *http.Request) {
	surveys, err := c.usecase.GetAllSurveys()
	if err != nil {
		http.Error(w, "failed to retrieve surveys: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(surveys)
}

func (c *SurveyController) EditSurveys(w http.ResponseWriter, r *http.Request) {
    var req entities.Survey
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
        return
    }
    if req.ID == 0 {
        http.Error(w, "missing survey id", http.StatusBadRequest)
        return
    }

    updated, err := c.usecase.UpdateSurvey(req)
    if err != nil {
        http.Error(w, "failed to update survey: "+err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(updated)
}

func (c *SurveyController) ShowSurvey(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    if idStr == "" {
        http.Error(w, "missing id param", http.StatusBadRequest)
        return
    }
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "invalid id param", http.StatusBadRequest)
        return
    }

    s, err := c.usecase.GetSurveyByID(id)
    if err != nil {
        http.Error(w, "survey not found: "+err.Error(), http.StatusNotFound)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(s)
}

// ...existing code...

// SubmitSurvey accepts a submission for a survey.
// Endpoint: POST /api/survey/{id}/submit
// Payload example:
// {
//   "submission_fields": [
//     {"value":"John Doe","type":"text"},
//     {"value":"5","type":"select"}
//   ]
// }
func (c *SurveyController) SubmitSurvey(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    if idStr == "" {
        http.Error(w, "missing survey id", http.StatusBadRequest)
        return
    }
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "invalid survey id", http.StatusBadRequest)
        return
    }

    var req entities.Submission
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
        return
    }
	uid, ok := middlewares.GetUserID(r.Context())
    if !ok {
        // If you prefer allowing anonymous submissions, remove this check and don't set SubmittedBy.
        http.Error(w, "unauthenticated", http.StatusUnauthorized)
        return
    }

    req.SurveyID = id
    req.SubmittedBy = uid

    created, err := c.usecase.CreateSubmission(req)
    if err != nil {
        http.Error(w, "failed to create submission: "+err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(created)
}