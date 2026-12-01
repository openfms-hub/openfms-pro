package router

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/openfms-hub/open-fms/internal/api/handler"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/core/commandbus"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	mediaservice "github.com/openfms-hub/open-fms/internal/service/media"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	"github.com/openfms-hub/open-fms/internal/service/ws"
)

type Deps struct {
	Repos *repository.Repositories
	DB    *sql.DB
	Redis interface {
		Ping(context.Context) error
		PublishCommandDispatch(context.Context, commandbus.DispatchMessage) error
	}
	AuthSvc   *auth.AuthService
	JWTSvc    *auth.JWTService
	Msgs      *auth.MessageStore
	WSHandler *ws.WSHandler
}

func New(deps *Deps) http.Handler {
	r := chi.NewRouter()

	r.Use(apimiddleware.RequestID)
	r.Use(apimiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost", "http://localhost:5173", "http://localhost:80"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"Link", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	healthH := handler.NewHealthHandler(deps.DB, deps.Redis)
	r.Get("/live", healthH.Live)
	r.Get("/ready", healthH.Ready)
	r.Get("/health", healthH.Ready)

	// The AMap SDK cannot send a login token; the signed path token identifies the tenant.
	// AMap's security mode requires the first path segment to be _AMapService, so this is not under /api.
	mapProxyH := handler.NewMapProxyHandler(deps.Repos, deps.JWTSvc.MapProxyTokenSigner())
	r.Get(handler.AmapProxyPathPrefix+"{token}/*", mapProxyH.ServeAmap)

	r.Route("/api", func(r chi.Router) {
		authHandler := auth.NewAuthHandler(deps.AuthSvc, deps.Msgs)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authHandler.LoginHandler)
			r.Post("/refresh", authHandler.RefreshHandler)
			r.Group(func(r chi.Router) {
				r.Use(auth.AuthMiddleware(deps.JWTSvc, deps.AuthSvc))
				r.Get("/me", authHandler.MeHandler)
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(auth.AuthMiddleware(deps.JWTSvc, deps.AuthSvc))
			r.Use(auth.PermissionMiddleware(deps.AuthSvc))

			scopeH := handler.NewOrganizationScopeHandler(deps.Repos, deps.Msgs)
			r.Get("/organization-scope", scopeH.Get)
			dashboardH := handler.NewDashboardHandler(deps.Repos)
			r.Get("/dashboard/overview", dashboardH.Overview)
			reportH := handler.NewReportHandler(deps.Repos)
			r.With(auth.RequirePermission("vehicle:read"), auth.RequirePermission("alert:read"), auth.RequirePermission("telemetry:read")).
				Get("/reports/operations-summary", reportH.OperationsSummary)
			searchH := handler.NewSearchHandler(deps.Repos)
			r.Get("/search", searchH.Search)
			organizationH := handler.NewOrganizationHandler(deps.Repos, deps.Msgs)
			r.With(auth.RequirePermission("organization:read")).
				Get("/organizations", organizationH.List)
			r.With(auth.RequirePermission("organization:write")).
				Post("/organizations", organizationH.Create)
			r.Route("/organizations/{id}", func(r chi.Router) {
				r.With(auth.RequirePermission("organization:read")).
					Get("/", organizationH.Get)
				r.With(auth.RequirePermission("organization:write")).
					Put("/", organizationH.Update)
				r.With(auth.RequirePermission("organization:write")).
					Delete("/", organizationH.Delete)
			})

			mapSettingsH := handler.NewMapSettingsHandler(deps.Repos, deps.Msgs).WithProxyTokenSigner(deps.JWTSvc.MapProxyTokenSigner())
			// Any signed-in user may read map settings: the response carries browser-side keys only.
			r.Get("/map-settings", mapSettingsH.Get)
			r.With(auth.RequirePermission("dictionary:read")).
				Get("/map-providers", mapSettingsH.ListProviders)
			r.With(auth.RequirePermission("dictionary:write")).
				Put("/map-providers/{id}/config", mapSettingsH.UpdateProviderConfig)
			r.With(auth.RequirePermission("dictionary:write")).
				Post("/map-providers/{id}/set-default", mapSettingsH.SetDefaultProvider)
			markerRuleH := handler.NewAssetMarkerRuleHandler(deps.Repos)
			r.With(auth.RequirePermission("dictionary:read")).
				Get("/asset-marker-rules", markerRuleH.List)
			r.With(auth.RequirePermission("dictionary:write")).
				Put("/asset-marker-rules", markerRuleH.Replace)

			assetH := handler.NewAssetHandler(deps.Repos, deps.Msgs)
			commandH := handler.NewCommandHandler(deps.Repos, deps.Msgs, deps.Redis)
			r.Route("/assets", func(r chi.Router) {
				r.With(auth.RequirePermission("vehicle:read")).
					Get("/", assetH.List)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("vehicle:read")).
						Get("/", assetH.Get)
					r.With(auth.RequirePermission("telemetry:read")).
						Get("/track", assetH.GetTrack)
					r.With(auth.RequirePermission("vehicle:read")).
						Get("/commands/available", commandH.AvailableForAsset)
					r.With(auth.RequirePermission("vehicle:write")).
						Post("/commands", commandH.CreateForAsset)
				})
			})
			r.Route("/commands", func(r chi.Router) {
				r.With(auth.RequirePermission("command:read")).
					Get("/", commandH.List)
				r.With(auth.RequirePermission("command:read")).
					Get("/{id}", commandH.Get)
				r.With(auth.RequirePermission("command:write")).
					Post("/{id}/cancel", commandH.Cancel)
				r.With(auth.RequirePermission("command:write")).
					Post("/{id}/retry", commandH.Retry)
			})

			driverH := handler.NewDriverHandler(deps.Repos)
			r.Route("/drivers", func(r chi.Router) {
				r.With(auth.RequirePermission("person:read")).Get("/", driverH.List)
				r.With(auth.RequirePermission("person:write")).Post("/", driverH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("person:read")).Get("/", driverH.Get)
					r.With(auth.RequirePermission("person:write")).Put("/", driverH.Update)
					r.With(auth.RequirePermission("person:write")).Delete("/", driverH.Disable)
					r.With(auth.RequirePermission("person:write")).Post("/enable", driverH.Enable)
					r.With(auth.RequirePermission("person:write")).Post("/suspend", driverH.Suspend)
				})
			})

			assignmentH := handler.NewDriverAssignmentHandler(deps.Repos)
			r.Route("/driver-asset-assignments", func(r chi.Router) {
				r.With(auth.RequirePermission("person:read"), auth.RequirePermission("vehicle:read")).Get("/", assignmentH.List)
				r.With(auth.RequirePermission("person:write"), auth.RequirePermission("vehicle:write")).Post("/", assignmentH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("person:read"), auth.RequirePermission("vehicle:read")).Get("/", assignmentH.Get)
					r.With(auth.RequirePermission("person:write"), auth.RequirePermission("vehicle:write")).Post("/end", assignmentH.End)
				})
			})

			deviceH := handler.NewDeviceHandler(deps.Repos, deps.Msgs)
			deviceCatalogH := handler.NewDeviceCatalogHandler(deps.Repos)
			ingestionDiagnosticsH := handler.NewIngestionDiagnosticsHandler(deps.Repos)
			r.With(auth.RequirePermission("device:read")).
				Get("/device-vendors", deviceCatalogH.ListVendors)
			r.With(auth.RequirePermission("dictionary:write")).
				Post("/device-vendors", deviceCatalogH.CreateVendor)
			r.With(auth.RequirePermission("dictionary:write")).
				Put("/device-vendors/{id}", deviceCatalogH.UpdateVendor)
			r.With(auth.RequirePermission("device:read")).
				Get("/device-models", deviceCatalogH.ListModels)
			r.With(auth.RequirePermission("dictionary:write")).
				Post("/device-models", deviceCatalogH.CreateModel)
			r.With(auth.RequirePermission("device:read")).
				Get("/device-models/{id}", deviceCatalogH.GetModel)
			r.With(auth.RequirePermission("dictionary:write")).
				Put("/device-models/{id}", deviceCatalogH.UpdateModel)
			r.With(auth.RequirePermission("device:read")).
				Get("/ingestion-diagnostics", ingestionDiagnosticsH.List)
			r.Route("/devices", func(r chi.Router) {
				r.With(auth.RequirePermission("device:read")).
					Get("/", deviceH.List)
				r.With(auth.RequirePermission("device:write")).
					Post("/", deviceH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("device:read")).
						Get("/", deviceH.Get)
					r.With(auth.RequirePermission("device:write")).
						Put("/", deviceH.Update)
					r.With(auth.RequirePermission("device:write")).
						Delete("/", deviceH.Delete)
					r.With(auth.RequirePermission("telemetry:read")).
						Get("/location", deviceH.GetLocation)
					r.With(auth.RequirePermission("telemetry:read")).
						Get("/track", deviceH.GetTrack)
					r.With(auth.RequirePermission("telemetry:read")).
						Get("/stats", deviceH.GetStats)
					r.With(auth.RequirePermission("device_identity:read")).
						Get("/identities", deviceH.ListIdentities)
					r.With(auth.RequirePermission("device_identity:write")).
						Post("/identities", deviceH.CreateIdentity)
					r.With(auth.RequirePermission("device:read")).
						Get("/components", deviceH.ListComponents)
					r.With(auth.RequirePermission("device:write")).
						Post("/components", deviceH.CreateComponent)
					r.With(auth.RequirePermission("device:write")).
						Post("/media-channels", deviceH.CreateMediaChannel)
					r.With(auth.RequirePermission("device:write"), auth.RequirePermission("asset_binding:write")).
						Post("/asset-binding", deviceH.BindAsset)
					r.With(auth.RequirePermission("device:write"), auth.RequirePermission("asset_binding:write")).
						Delete("/asset-binding", deviceH.UnbindAsset)
				})
			})

			vehicleH := handler.NewVehicleHandler(deps.Repos, deps.Msgs)
			r.Route("/vehicles", func(r chi.Router) {
				r.With(auth.RequirePermission("vehicle:read")).
					Get("/", vehicleH.List)
				r.With(auth.RequirePermission("vehicle:write")).
					Post("/", vehicleH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("vehicle:read")).
						Get("/", vehicleH.Get)
					r.With(auth.RequirePermission("vehicle:write")).
						Put("/", vehicleH.Update)
					r.With(auth.RequirePermission("vehicle:write")).
						Delete("/", vehicleH.Delete)
				})
			})

			fleetH := handler.NewFleetHandler(deps.Repos, deps.Msgs)
			r.Route("/fleets", func(r chi.Router) {
				r.With(auth.RequirePermission("fleet:read")).
					Get("/", fleetH.List)
				r.With(auth.RequirePermission("fleet:write")).
					Post("/", fleetH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("fleet:read")).
						Get("/", fleetH.Get)
					r.With(auth.RequirePermission("fleet:write")).
						Put("/", fleetH.Update)
					r.With(auth.RequirePermission("fleet:write")).
						Delete("/", fleetH.Delete)
				})
			})

			alertH := handler.NewAlertHandler(deps.Repos, deps.Msgs)
			r.Route("/alerts", func(r chi.Router) {
				r.With(auth.RequirePermission("alert:read")).
					Get("/", alertH.List)
				r.With(auth.RequirePermission("alert:read")).
					Get("/{id}", alertH.Get)
				r.With(auth.RequirePermission("alert:read")).
					Get("/{id}/events", alertH.Events)
				r.With(auth.RequirePermission("alert:write")).
					Patch("/{id}/ack", alertH.Acknowledge)
				r.With(auth.RequirePermission("alert:write")).
					Patch("/{id}/acknowledge", alertH.Acknowledge)
				r.With(auth.RequirePermission("alert:write")).
					Post("/{id}/comments", alertH.Comment)
				r.With(auth.RequirePermission("alert:write")).
					Patch("/{id}/close", alertH.Close)
			})

			mediaH := handler.NewMediaHandler(deps.Repos, deps.Msgs, mediaservice.NewEmbeddedPreviewResolver())
			r.Route("/media", func(r chi.Router) {
				r.With(auth.RequirePermission("alert:read")).
					Get("/{id}", mediaH.Get)
				r.With(auth.RequirePermission("alert:read")).
					Get("/{id}/preview", mediaH.Preview)
			})

			notificationH := handler.NewNotificationHandler(deps.Repos, deps.Msgs)
			r.Route("/notifications", func(r chi.Router) {
				r.With(auth.RequirePermission("alert:read")).
					Get("/", notificationH.List)
				r.With(auth.RequirePermission("alert:read")).
					Get("/unread-count", notificationH.UnreadCount)
				r.With(auth.RequirePermission("alert:read")).
					Patch("/read-all", notificationH.MarkAllRead)
				r.With(auth.RequirePermission("alert:read")).
					Patch("/{id}/read", notificationH.MarkRead)
			})

			alertRuleH := handler.NewAlertRuleHandler(deps.Repos, deps.Msgs)
			r.Route("/alert-rules", func(r chi.Router) {
				r.With(auth.RequirePermission("alert:read")).
					Get("/", alertRuleH.List)
				r.With(auth.RequirePermission("alert:write")).
					Post("/", alertRuleH.Create)
				r.With(auth.RequirePermission("alert:write")).
					Put("/{id}", alertRuleH.Update)
			})

			geofenceH := handler.NewGeofenceHandler(deps.Repos, deps.Msgs)
			r.Route("/geofences", func(r chi.Router) {
				r.With(auth.RequirePermission("geofence:read")).
					Get("/", geofenceH.List)
				r.With(auth.RequirePermission("geofence:write")).
					Post("/", geofenceH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("geofence:read")).
						Get("/", geofenceH.Get)
					r.With(auth.RequirePermission("geofence:write")).
						Put("/", geofenceH.Update)
					r.With(auth.RequirePermission("geofence:write")).
						Delete("/", geofenceH.Delete)
				})
			})

			unknownDeviceH := handler.NewUnknownDeviceHandler(deps.Repos, deps.Msgs)
			r.Route("/unknown-devices", func(r chi.Router) {
				r.With(auth.RequirePermission("unknown_device:read")).
					Get("/", unknownDeviceH.List)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("unknown_device:read")).
						Get("/", unknownDeviceH.Get)
					r.With(auth.RequirePermission("unknown_device:write")).
						Post("/ignore", unknownDeviceH.Ignore)
					r.With(auth.RequirePermission("unknown_device:write")).
						Post("/block", unknownDeviceH.Block)
					r.With(auth.RequirePermission("unknown_device:write")).
						Post("/claim", unknownDeviceH.Claim)
					r.With(auth.RequirePermission("unknown_device:write")).
						Post("/claim-new-device", unknownDeviceH.ClaimNewDevice)
					r.With(auth.RequirePermission("unknown_device:write")).
						Post("/claim-existing-device", unknownDeviceH.ClaimExistingDevice)
					r.With(auth.RequirePermission("unknown_device:write")).
						Post("/bind-asset", unknownDeviceH.BindAsset)
				})
			})

			userH := handler.NewUserHandler(deps.Repos, deps.Msgs)
			r.Route("/users", func(r chi.Router) {
				r.With(auth.RequirePermission("user:read")).
					Get("/", userH.List)
				r.With(auth.RequirePermission("user:write")).
					Post("/", userH.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("user:read")).
						Get("/", userH.Get)
					r.With(auth.RequirePermission("user:write")).
						Put("/", userH.Update)
					r.With(auth.RequirePermission("user:write")).
						Delete("/", userH.Delete)
				})
			})

			accessH := handler.NewAccessManagementHandler(deps.Repos)
			r.Route("/accounts", func(r chi.Router) {
				r.With(auth.RequirePermission("account:read")).Get("/", accessH.ListAccounts)
				r.With(auth.RequirePermission("account:write")).Post("/", accessH.CreateAccount)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("account:read")).Get("/", accessH.GetAccount)
					r.With(auth.RequirePermission("account:write")).Put("/", accessH.UpdateAccount)
					r.With(auth.RequirePermission("account:write")).Delete("/", accessH.DisableAccount)
					r.With(auth.RequirePermission("account:write")).Post("/enable", accessH.EnableAccount)
					r.With(auth.RequirePermission("account:write")).Post("/reset-password", accessH.ResetPassword)
					r.With(auth.RequirePermission("account:read"), auth.RequirePermission("role:read")).Get("/role-bindings", accessH.ListBindings)
					r.With(auth.RequirePermission("account:write"), auth.RequirePermission("role:write")).Put("/role-bindings", accessH.ReplaceBindings)
				})
			})
			r.Route("/roles", func(r chi.Router) {
				r.With(auth.RequirePermission("role:read")).Get("/", accessH.ListRoles)
				r.With(auth.RequirePermission("role:write")).Post("/", accessH.CreateRole)
				r.Route("/{id}", func(r chi.Router) {
					r.With(auth.RequirePermission("role:read")).Get("/", accessH.GetRole)
					r.With(auth.RequirePermission("role:write")).Put("/", accessH.UpdateRole)
					r.With(auth.RequirePermission("role:write")).Delete("/", accessH.ArchiveRole)
					r.With(auth.RequirePermission("role:write")).Put("/permissions", accessH.ReplacePermissions)
				})
			})
			r.With(auth.RequirePermission("role:read")).Get("/permissions", accessH.ListPermissions)

			auditH := handler.NewAuditHandler(deps.Repos)
			r.Route("/audit-logs", func(r chi.Router) {
				r.With(auth.RequirePermission("audit:read")).Get("/", auditH.List)
				r.With(auth.RequirePermission("audit:read")).Get("/{id}", auditH.Get)
			})
		})

		if deps.WSHandler != nil {
			// Not behind AuthMiddleware: browsers authenticate WebSockets with ?token=.
			// WSHandler validates the token, its type and the account state itself.
			r.Get("/ws", deps.WSHandler.ServeWS)
		}
	})

	return r
}
