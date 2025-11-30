package main

import (
	"log"
	"net/http"

	"survey/pkg/db"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"survey/pkg/email"

	"survey/middlewares"

	usersControllers "survey/users/controllers"
	usersUsecases "survey/users/usecases"
	usersRepositories "survey/users/repositories"

	surveysControllers "survey/surveys/controllers"
    surveysUsecases "survey/surveys/usecases"
    surveysRepositories "survey/surveys/repositories"
)

func main() {
	// Setup database connection
	connStr := "user=asif password=mySecret dbname=survey_db sslmode=disable"
	database, err := db.NewPostgresDB(connStr)
	if err != nil {
		log.Fatal(err)
	}

	// Surveys components are not wired up yet; initialize them when controllers/constructors are available.

	// Load SMTP credentials from environment variables
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"
	smtpEmail := "heyno143@gmail.com"
	smtpPass := "vmig eyey hqyc mpje"
	appHost := "http://localhost:3001"

	// User authentication setup
	emailService := email.NewSMTPService(smtpHost, smtpPort, smtpEmail, smtpPass)
	userRepo := usersRepositories.NewUserRepository(database)
	userUsecase := usersUsecases.NewUserUsecase(userRepo, emailService, appHost)
	userController := usersControllers.NewUserController(userUsecase, userRepo)


	surveyRepo := surveysRepositories.NewSurveyRepository(database)
    surveyUsecase := surveysUsecases.NewSurveyUsecase(surveyRepo)
    surveyController := surveysControllers.NewSurveyController(surveyUsecase)

	// Setup router
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:5173", "*"}, 
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // 5 minutes
	}))
	r.Use(middleware.Logger)
	r.Post("/register", userController.RegisterHandler)
	r.Post("/login", userController.LoginHandler)
	r.Get("/verify", userController.VerifyEmail)

	r.Route("/api", func(r chi.Router) {
		r.Use(middlewares.JWTMiddleware(userRepo))
		r.Get("/profile", userController.GetProfile)                                                  // get profile
		r.Route("/survey", func(r chi.Router) {
			r.Get("/", surveyController.GetAllSurveys)
			r.Post("/create", surveyController.CreateSurveys)
			r.Put("/{id}", surveyController.EditSurveys)
            r.Get("/{id}", surveyController.ShowSurvey)

			r.Post("/{id}/submit", surveyController.SubmitSurvey)
		})
	})

	// Start server
	log.Println("Server running on port 3001")
	http.ListenAndServe(":3001", r)
}
