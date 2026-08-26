package console

import (
	"encoding/json"
	"net/http"
)

type pumpStartRequest struct {
	PumpID string `json:"pump_id"`
}

type tankRequest struct {
	TankID string `json:"tank_id"`
}

type gaugeRequest struct {
	TankID  string `json:"tank_id"`
	GaugeID string `json:"gauge_id"`
}

type offsetRequest struct {
	TankID string  `json:"tank_id"`
	Offset float64 `json:"offset"`
}

type setpointRequest struct {
	PumpID   string  `json:"pump_id"`
	Setpoint float64 `json:"setpoint"`
}

type amountRequest struct {
	TankID string  `json:"tank_id"`
	Amount float64 `json:"amount"`
}

type pressureRequest struct {
	TankID   string  `json:"tank_id"`
	Pressure float64 `json:"pressure"`
}

func (s *Server) handleState(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.StateView())
}

func (s *Server) handlePumpStart(w http.ResponseWriter, req *http.Request) {
	var payload pumpStartRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.StartPump(payload.PumpID); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInletOpen(w http.ResponseWriter, req *http.Request) {
	var payload tankRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.OpenInlet(payload.TankID); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInletRefill(w http.ResponseWriter, req *http.Request) {
	var payload tankRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.RefillInlet(payload.TankID); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleEsdTrip(w http.ResponseWriter, req *http.Request) {
	if err := s.svc.TripEsd(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleEsdRetrip(w http.ResponseWriter, req *http.Request) {
	if err := s.svc.ReTripEsd(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleTankChange(w http.ResponseWriter, req *http.Request) {
	if err := s.svc.ChangeTank(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleTankRetry(w http.ResponseWriter, req *http.Request) {
	if err := s.svc.RetryChangeTank(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleLevelSwitch(w http.ResponseWriter, req *http.Request) {
	var payload gaugeRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.SwitchGauge(payload.TankID, payload.GaugeID); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleLevelConfirm(w http.ResponseWriter, req *http.Request) {
	var payload tankRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.ConfirmGauge(payload.TankID); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleLevelRecalibrate(w http.ResponseWriter, req *http.Request) {
	var payload offsetRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.Recalibrate(payload.TankID, payload.Offset); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleLevelFill(w http.ResponseWriter, req *http.Request) {
	var payload amountRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.FillTank(payload.TankID, payload.Amount); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleLevelDraw(w http.ResponseWriter, req *http.Request) {
	var payload amountRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.DrawTank(payload.TankID, payload.Amount); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInertAlarm(w http.ResponseWriter, req *http.Request) {
	var payload tankRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.AlarmInert(payload.TankID); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInertPressure(w http.ResponseWriter, req *http.Request) {
	var payload pressureRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.SetInertPressure(payload.TankID, payload.Pressure); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInertClear(w http.ResponseWriter, req *http.Request) {
	var payload tankRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.ClearInertAlarm(payload.TankID); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleHeaderSetpoint(w http.ResponseWriter, req *http.Request) {
	var payload setpointRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.SetHeaderSetpoint(payload.PumpID, payload.Setpoint); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handlePumpRamp(w http.ResponseWriter, req *http.Request) {
	var payload setpointRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.svc.RampPump(payload.PumpID, payload.Setpoint); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleEsdTest(w http.ResponseWriter, req *http.Request) {
	if err := s.svc.TestEsd(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleEsdReset(w http.ResponseWriter, req *http.Request) {
	if err := s.svc.ResetEsd(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}
