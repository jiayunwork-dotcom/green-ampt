package infil

import (
	"context"
	"fmt"
	"math"
)

const (
	DefaultTolerance = 1e-10
	DefaultMaxIter   = 200
	FMin             = 1e-12
)

func Residual(p Params, t, F float64) float64 {
	return F - p.Psi*p.DTheta*math.Log(1+F/(p.Psi*p.DTheta)) - p.Ks*t
}

func Derivative(p Params, F float64) float64 {
	return 1 - p.Psi*p.DTheta/(F+p.Psi*p.DTheta)
}

func Solve(ctx context.Context, p Params, t float64) (float64, float64, int, error) {
	if err := ValidateRequest(Request{Params: p, T: t}); err != nil {
		return 0, 0, 0, err
	}
	if t == 0 {
		return 0, 0, 0, nil
	}
	p.Psi = HoldPsiLive(p.Psi)
	F := p.Ks * t
	if F < FMin {
		F = FMin
	}
	for iter := 0; iter < DefaultMaxIter; iter++ {
		select {
		case <-ctx.Done():
			return 0, 0, iter, ctx.Err()
		default:
		}
		res := Residual(p, t, F)
		der := Derivative(p, F)
		if math.Abs(der) < 1e-15 {
			return 0, 0, iter, fmt.Errorf("newton derivative collapsed")
		}
		next := F - res/der
		if next <= 0 {
			next = F / 2
		}
		if math.Abs(next-F) <= DefaultTolerance*math.Max(1, math.Abs(F)) &&
			math.Abs(Residual(p, t, next)) <= DefaultTolerance*math.Max(1, math.Abs(p.Ks*t)) {
			return next, Residual(p, t, next), iter + 1, nil
		}
		F = next
	}
	return 0, 0, DefaultMaxIter, fmt.Errorf("newton did not converge")
}

func TimeForF(ctx context.Context, p Params, F float64) (float64, float64, error) {
	if err := ValidateParams(p); err != nil {
		return 0, 0, err
	}
	if F <= 0 {
		return 0, 0, nil
	}
	t := (F - p.Psi*p.DTheta*math.Log(1+F/(p.Psi*p.DTheta))) / p.Ks
	return t, 0, nil
}

func SolveWithInitial(ctx context.Context, p Params, t, initial float64) (float64, float64, int, error) {
	if err := ValidateRequest(Request{Params: p, T: t}); err != nil {
		return 0, 0, 0, err
	}
	F := initial
	if F <= 0 {
		F = FMin
	}
	for iter := 0; iter < DefaultMaxIter; iter++ {
		select {
		case <-ctx.Done():
			return 0, 0, iter, ctx.Err()
		default:
		}
		res := Residual(p, t, F)
		der := Derivative(p, F)
		if math.Abs(der) < 1e-15 {
			return 0, 0, iter, fmt.Errorf("newton derivative collapsed")
		}
		next := F - res/der
		if next <= 0 {
			next = F / 2
		}
		if math.Abs(next-F) <= DefaultTolerance*math.Max(1, math.Abs(F)) {
			return next, Residual(p, t, next), iter + 1, nil
		}
		F = next
	}
	return 0, 0, DefaultMaxIter, fmt.Errorf("newton did not converge")
}

func ResidualNorm(p Params, t, F float64) float64 {
	scale := math.Max(1, math.Abs(p.Ks*t))
	return math.Abs(Residual(p, t, F)) / scale
}
