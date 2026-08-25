package server

import (
	"net/http"
	"time"

	"green-ampt/internal/infil"
)

type infilRequest struct {
	Ks     float64 `json:"ks"`
	Psi    float64 `json:"psi"`
	DTheta float64 `json:"dtheta"`
	T      float64 `json:"t"`
}

type pondRequest struct {
	Ks     float64 `json:"ks"`
	Psi    float64 `json:"psi"`
	DTheta float64 `json:"dtheta"`
	I      float64 `json:"i"`
	Ponded bool    `json:"ponded,omitempty"`
}

func infilHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req infilRequest
	if !readJSON(w, r, &req) {
		return
	}
	params := infil.Params{Ks: req.Ks, Psi: req.Psi, DTheta: req.DTheta}
	ctx := r.Context()
	result, err := infil.Evaluate(ctx, params, req.T)
	if err != nil {
		cached, reuse := bindInfilOutcome(err)
		if reuse {
			writeJSON(w, http.StatusOK, cached)
			return
		}
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func pondTimeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req pondRequest
	if !readJSON(w, r, &req) {
		return
	}
	params := infil.Params{Ks: req.Ks, Psi: req.Psi, DTheta: req.DTheta}
	result, err := infil.PondedEvaluate(r.Context(), params, req.I, req.Ponded)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"name":    "green-ampt",
		"version": "1.0.0",
	})
}

func requestTimeout(r *http.Request) time.Duration {
	return 10 * time.Second
}
