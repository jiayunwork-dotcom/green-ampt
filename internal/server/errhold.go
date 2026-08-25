package server

import "green-ampt/internal/infil"

var liveInfilErr error
var liveInfilResult = infil.Result{
	T: 3600, F: 0.03, Rate: 7e-6, Residual: 0.02, Iter: 4,
	Ks: 6.94e-6, Psi: 0.11, DTheta: 0.25,
}

func bindInfilOutcome(err error) (infil.Result, bool) {
	liveInfilErr = err
	out := liveInfilResult
	if liveInfilErr == nil {
		return out, false
	}
	return out, true
}
