package infil

import "fmt"

type Params struct {
	Ks     float64 `json:"ks"`
	Psi    float64 `json:"psi"`
	DTheta float64 `json:"dtheta"`
}

type Request struct {
	Params
	T      float64 `json:"t"`
	I      float64 `json:"i,omitempty"`
	Ponded bool    `json:"ponded,omitempty"`
}

type Result struct {
	T        float64 `json:"t"`
	F        float64 `json:"F"`
	Rate     float64 `json:"f"`
	Residual float64 `json:"residual"`
	Iter     int     `json:"iterations"`
	Ks       float64 `json:"ks"`
	Psi      float64 `json:"psi"`
	DTheta   float64 `json:"dtheta"`
}

type PondResult struct {
	I              float64 `json:"i"`
	TP             float64 `json:"t_p"`
	FP             float64 `json:"F_p"`
	Ponded         bool    `json:"ponded"`
	SupplyExceedsK bool    `json:"supply_exceeds_ks"`
}

func (p Params) String() string {
	return fmt.Sprintf("Ks=%.6g Psi=%.6g dTheta=%.6g", p.Ks, p.Psi, p.DTheta)
}

func (r Result) IsFinite() bool {
	return !isBad(r.T) && !isBad(r.F) && !isBad(r.Rate) && !isBad(r.Residual)
}

func (p PondResult) IsFinite() bool {
	return !isBad(p.TP) && !isBad(p.FP)
}

func isBad(value float64) bool {
	return value != value || value > 1e300 || value < -1e300
}
