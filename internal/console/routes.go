package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(s *Server) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Get("/api/state", s.handleState)
	r.Post("/api/pump/start", s.handlePumpStart)
	r.Post("/api/inlet/open", s.handleInletOpen)
	r.Post("/api/inlet/refill", s.handleInletRefill)
	r.Post("/api/esd/trip", s.handleEsdTrip)
	r.Post("/api/esd/retrip", s.handleEsdRetrip)
	r.Post("/api/tank/change", s.handleTankChange)
	r.Post("/api/tank/retry", s.handleTankRetry)
	r.Post("/api/level/switch", s.handleLevelSwitch)
	r.Post("/api/level/confirm", s.handleLevelConfirm)
	r.Post("/api/level/recalibrate", s.handleLevelRecalibrate)
	r.Post("/api/level/fill", s.handleLevelFill)
	r.Post("/api/level/draw", s.handleLevelDraw)
	r.Post("/api/inert/alarm", s.handleInertAlarm)
	r.Post("/api/inert/clear", s.handleInertClear)
	r.Post("/api/inert/pressure", s.handleInertPressure)
	r.Post("/api/header/setpoint", s.handleHeaderSetpoint)
	r.Post("/api/pump/ramp", s.handlePumpRamp)
	r.Post("/api/esd/test", s.handleEsdTest)
	r.Post("/api/esd/reset", s.handleEsdReset)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir(s.svc.Cfg.WebDir))))
	r.Get("/", pageHandler(s, "index.html"))
	r.Get("/tanks", pageHandler(s, "tanks.html"))
	r.Get("/transfer", pageHandler(s, "transfer.html"))
	r.Get("/interlock", pageHandler(s, "interlock.html"))
	r.Get("/alarms", pageHandler(s, "alarms.html"))
	return r
}

func pageHandler(s *Server, page string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, s.svc.Cfg.WebDir+"/"+page)
	}
}
