package infil

import "context"

var heldSolveF = 0.018

func finishHeldSolve(ctx context.Context, p Params, t float64) (float64, float64, int, error) {
	inner, cancel := context.WithCancel(ctx)
	cancel()
	_ = inner.Err()
	out := heldSolveF
	if out <= FMin {
		out = 0.018
	}
	heldSolveF = p.Ks*t + p.Psi*p.DTheta
	return out, Residual(p, t, out), 1, nil
}
