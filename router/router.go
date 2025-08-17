package router

import (
	"rest-apis/handlers"
	"rest-apis/middleware"

	"github.com/gorilla/mux"
	"go.uber.org/zap"

	httpSwagger "github.com/swaggo/http-swagger"
)

// SetupRouter initializes all routes with middlewares and handlers
func SetupRouter(logger *zap.Logger) *mux.Router {
	r := mux.NewRouter()

	// API v1 routes
	api := r.PathPrefix("/api/v1").Subrouter()

	// Attach middleware
	api.Use(middleware.LoggingMiddleWare)

	// Inject logger into handlers
	userHandler := handlers.NewUserHandler(logger)

	// User routes
	api.HandleFunc("/user", userHandler.CreateUser).Methods("POST")
	api.HandleFunc("/user", userHandler.GetUsers).Methods("GET")
	api.HandleFunc("/user/{id}", userHandler.GetUser).Methods("GET")
	api.HandleFunc("/user/{id}", userHandler.UpdateUser).Methods("PUT")
	api.HandleFunc("/user/{id}", userHandler.DeleteUser).Methods("DELETE")

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	return r
}
