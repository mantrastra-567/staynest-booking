package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/vishal567vicky-ctrl/staynest-booking/config"
	"github.com/vishal567vicky-ctrl/staynest-booking/handlers"
	"github.com/vishal567vicky-ctrl/staynest-booking/middleware"
)

func main() {
	cfg := config.Load()
	if err := config.ConnectDB(); err != nil {
		log.Printf("[DB] Connection warning: %v", err)
	}
	_ = config.ConnectRedis()

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		handlers.RespondJSON(w, 200, map[string]interface{}{"success": true, "status": "ok"})
	})

	r.Post("/api/auth/register", handlers.Register)
	r.Post("/api/auth/login", handlers.Login)
	r.Post("/api/upload", handlers.UploadImage)

	r.Get("/api/properties", handlers.ListProperties)
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Post("/api/bookings", handlers.CreateBooking)
		r.With(middleware.AdminOnly).Post("/api/properties", handlers.CreateProperty)
		r.With(middleware.AdminOnly).Put("/api/properties/{id}", handlers.UpdateProperty)
		r.With(middleware.AdminOnly).Delete("/api/properties/{id}", handlers.DeleteProperty)
		r.With(middleware.AdminOnly).Get("/api/admin/records", handlers.ListBookings)
		r.With(middleware.AdminOnly).Put("/api/bookings/{id}/status", handlers.UpdateBookingStatus)
		r.With(middleware.AdminOnly).Get("/api/admin/users", handlers.ListAdminUsers)
		r.With(middleware.AdminOnly).Post("/api/admin/users/{id}/reset-password", handlers.ResetUserPassword)
		r.With(middleware.AdminOnly).Get("/api/admin/audit", handlers.GetAuditLogs)
		r.With(middleware.SuperAdminOnly).Post("/api/admin/admins", handlers.CreateAdminUser)
		r.With(middleware.SuperAdminOnly).Delete("/api/admin/admins/{id}", handlers.DeleteAdminUser)
	})

	log.Printf("StayNest Booking API running on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
