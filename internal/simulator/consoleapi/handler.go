package consoleapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	simruntime "github.com/openfms-hub/open-fms/internal/simulator/runtime"
)

type Handler struct {
	manager   *simruntime.Manager
	static    fs.FS
	buildInfo BuildInfo
}

type BuildInfo struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Time    string `json:"time"`
}

func New(manager *simruntime.Manager, static fs.FS) http.Handler {
	return NewWithBuildInfo(manager, static, BuildInfo{Version: "dev", Commit: "dev", Time: "dev"})
}

func NewWithBuildInfo(manager *simruntime.Manager, static fs.FS, buildInfo BuildInfo) http.Handler {
	h := &Handler{manager: manager, static: static, buildInfo: normalizeBuildInfo(buildInfo)}
	r := chi.NewRouter()
	r.Get("/health", h.health)
	r.Route("/api", func(r chi.Router) {
		r.Get("/build-info", h.buildInfoHandler)
		r.Get("/scenarios", h.scenarios)
		r.Post("/devices/generate", h.generate)
		r.Get("/devices", h.devices)
		r.Get("/devices/{id}", h.device)
		r.Post("/devices/{id}/connect", h.connect)
		r.Post("/devices/{id}/disconnect", h.disconnect)
		r.Post("/devices/{id}/start-reporting", h.startReporting)
		r.Post("/devices/{id}/stop-reporting", h.stopReporting)
		r.Post("/devices/{id}/send-location", h.sendLocation)
		r.Post("/devices/{id}/trigger-alert", h.triggerAlert)
		r.Post("/devices/{id}/faults", h.injectFault)
		r.Post("/devices/{id}/settings", h.applySettings)
		r.Post("/devices/{id}/route-csv", h.applyRouteCSV)
		r.Get("/devices/{id}/events", h.events)
		r.Delete("/events", h.clearEvents)
		r.Get("/events/stream", h.stream)
	})
	if static != nil {
		fileServer := http.FileServer(http.FS(static))
		r.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			fileServer.ServeHTTP(w, r)
		}))
	}
	return r
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (h *Handler) buildInfoHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.buildInfo)
}
func (h *Handler) scenarios(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": h.manager.Scenarios()})
}
func (h *Handler) devices(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": h.manager.Devices()})
}

func (h *Handler) generate(w http.ResponseWriter, r *http.Request) {
	var req simruntime.GenerateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	items, err := h.manager.Generate(req)
	if err != nil {
		writeManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"items": items})
}

func (h *Handler) device(w http.ResponseWriter, r *http.Request) {
	h.withDeviceAction(w, r, h.manager.Device)
}
func (h *Handler) connect(w http.ResponseWriter, r *http.Request) {
	h.withDeviceAction(w, r, h.manager.Connect)
}
func (h *Handler) disconnect(w http.ResponseWriter, r *http.Request) {
	h.withDeviceAction(w, r, h.manager.Disconnect)
}
func (h *Handler) startReporting(w http.ResponseWriter, r *http.Request) {
	h.withDeviceAction(w, r, h.manager.StartReporting)
}
func (h *Handler) stopReporting(w http.ResponseWriter, r *http.Request) {
	h.withDeviceAction(w, r, h.manager.StopReporting)
}
func (h *Handler) sendLocation(w http.ResponseWriter, r *http.Request) {
	h.withDeviceAction(w, r, h.manager.SendLocation)
}

func (h *Handler) triggerAlert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Alert string `json:"alert"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	view, err := h.manager.TriggerAlert(chi.URLParam(r, "id"), strings.TrimSpace(req.Alert))
	if err != nil {
		writeManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) injectFault(w http.ResponseWriter, r *http.Request) {
	var req simruntime.FaultRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	view, err := h.manager.InjectFault(chi.URLParam(r, "id"), req)
	if err != nil {
		writeManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) applySettings(w http.ResponseWriter, r *http.Request) {
	var req simruntime.DeviceSettingsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	view, err := h.manager.ApplySettings(chi.URLParam(r, "id"), req)
	if err != nil {
		writeManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) applyRouteCSV(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid CSV upload: %w", err))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("CSV file field is required"))
		return
	}
	defer file.Close()
	view, summary, err := h.manager.ApplyRouteCSV(chi.URLParam(r, "id"), header.Filename, file)
	if err != nil {
		writeManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"device": view, "route_summary": summary})
}

func (h *Handler) events(w http.ResponseWriter, r *http.Request) {
	items, err := h.manager.Events(chi.URLParam(r, "id"))
	if err != nil {
		writeManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) clearEvents(w http.ResponseWriter, _ *http.Request) {
	h.manager.ClearEvents()
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, errors.New("streaming is unavailable"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	events, unsubscribe := h.manager.Subscribe()
	defer unsubscribe()
	for {
		select {
		case <-r.Context().Done():
			return
		case event := <-events:
			payload, _ := json.Marshal(event)
			_, _ = fmt.Fprintf(w, "id: %d\ndata: %s\n\n", event.ID, payload)
			flusher.Flush()
		}
	}
}

func (h *Handler) withDeviceAction(w http.ResponseWriter, r *http.Request, action func(string) (simruntime.DeviceView, error)) {
	view, err := action(chi.URLParam(r, "id"))
	if err != nil {
		writeManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("invalid JSON body: only one object is allowed")
	}
	return nil
}

func normalizeBuildInfo(info BuildInfo) BuildInfo {
	if strings.TrimSpace(info.Version) == "" {
		info.Version = "dev"
	}
	if strings.TrimSpace(info.Commit) == "" {
		info.Commit = "dev"
	}
	if strings.TrimSpace(info.Time) == "" {
		info.Time = "dev"
	}
	return info
}

func writeManagerError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, simruntime.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, simruntime.ErrConflict):
		writeError(w, http.StatusConflict, err)
	default:
		writeError(w, http.StatusBadRequest, err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"message": err.Error()}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
