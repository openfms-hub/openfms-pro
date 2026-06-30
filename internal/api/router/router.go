package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/openfms-hub/open-fms/internal/api/handler"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	"github.com/openfms-hub/open-fms/internal/service/ws"
)

type Deps struct {
	Repos     *repository.Repositories
	AuthSvc   *auth.AuthService
	JWTSvc    *auth.JWTService
	Msgs      *auth.MessageStore
	WSHandler *ws.WSHandler
}

func New(deps *Deps) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost", "http://localhost:5173", "http://localhost:80"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api", func(r chi.Router) {
		authHandler := auth.NewAuthHandler(deps.AuthSvc, deps.Msgs)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authHandler.LoginHandler)
			r.Post("/refresh", authHandler.RefreshHandler)
			r.Group(func(r chi.Router) {
				r.Use(auth.AuthMiddleware(deps.JWTSvc))
				r.Get("/me", authHandler.MeHandler)
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(auth.AuthMiddleware(deps.JWTSvc))
			r.Use(auth.PermissionMiddleware(deps.AuthSvc))

			deviceH := handler.NewDeviceHandler(deps.Repos, deps.Msgs)
			r.Route("/devices", func(r chi.Router) {
				r.Get("/", deviceH.List)
				r.Post("/", deviceH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", deviceH.Get)
					r.Put("/", deviceH.Update)
					r.Delete("/", deviceH.Delete)
					r.Get("/location", deviceH.GetLocation)
					r.Get("/track", deviceH.GetTrack)
					r.Get("/stats", deviceH.GetStats)
				})
			})

			vehicleH := handler.NewVehicleHandler(deps.Repos, deps.Msgs)
			r.Route("/vehicles", func(r chi.Router) {
				r.Get("/", vehicleH.List)
				r.Post("/", vehicleH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", vehicleH.Get)
					r.Put("/", vehicleH.Update)
					r.Delete("/", vehicleH.Delete)
				})
			})

			fleetH := handler.NewFleetHandler(deps.Repos, deps.Msgs)
			r.Route("/fleets", func(r chi.Router) {
				r.Get("/", fleetH.List)
				r.Post("/", fleetH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", fleetH.Get)
					r.Put("/", fleetH.Update)
					r.Delete("/", fleetH.Delete)
				})
			})

			alertH := handler.NewAlertHandler(deps.Repos, deps.Msgs)
			r.Route("/alerts", func(r chi.Router) {
				r.Get("/", alertH.List)
				r.Patch("/{id}/ack", alertH.Acknowledge)
			})

			geofenceH := handler.NewGeofenceHandler(deps.Repos, deps.Msgs)
			r.Route("/geofences", func(r chi.Router) {
				r.Get("/", geofenceH.List)
				r.Post("/", geofenceH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", geofenceH.Get)
					r.Put("/", geofenceH.Update)
					r.Delete("/", geofenceH.Delete)
				})
			})

			userH := handler.NewUserHandler(deps.Repos, deps.Msgs)
			r.Route("/users", func(r chi.Router) {
				r.Get("/", userH.List)
				r.Post("/", userH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", userH.Get)
					r.Put("/", userH.Update)
					r.Delete("/", userH.Delete)
				})
			})

			roleH := handler.NewRoleHandler(deps.Repos, deps.Msgs)
			r.Route("/roles", func(r chi.Router) {
				r.Get("/", roleH.List)
				r.Post("/", roleH.Create)
				r.Post("/{id}/permissions", roleH.AssignPermissions)
			})
		})

		if deps.WSHandler != nil {
			r.Group(func(r chi.Router) {
				r.Use(auth.AuthMiddleware(deps.JWTSvc))
				r.Get("/ws", deps.WSHandler.ServeWS)
			})
		}
	})

	return r
}
