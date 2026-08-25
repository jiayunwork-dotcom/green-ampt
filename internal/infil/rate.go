package infil

import (
	"context"
	"fmt"
	"math"
)

const InitialRateCap = 1e6

func InfiltrationRate(p Params, F float64) (float64, error) {
	if err := ValidateParams(p); err != nil {
		return 0, err
	}
	if F < 0 {
		return 0, fmt.Errorf("cumulative infiltration F must be non-negative")
	}
	if F == 0 {
		return InitialRate(p), nil
	}
	return p.Ks * (1 + p.Psi*p.DTheta/F), nil
}

func InitialRate(p Params) float64 {
	value := p.Ks * (1 + p.Psi*p.DTheta/FMin)
	if value > p.Ks*InitialRateCap {
		return p.Ks * InitialRateCap
	}
	return value
}

func RateAtTime(ctx context.Context, p Params, t float64) (float64, float64, float64, int, error) {
	F, residual, iter, err := Solve(ctx, p, t)
	if err != nil {
		return 0, 0, 0, iter, err
	}
	rate, err := InfiltrationRate(p, F)
	if err != nil {
		return 0, 0, 0, iter, err
	}
	return F, rate, residual, iter, nil
}

func Evaluate(ctx context.Context, p Params, t float64) (Result, error) {
	if err := ValidateRequest(Request{Params: p, T: t}); err != nil {
		return Result{}, err
	}
	F, residual, iter, err := Solve(ctx, p, t)
	if err != nil {
		return Result{}, err
	}
	rate, err := InfiltrationRate(p, F)
	if err != nil {
		return Result{}, err
	}
	result := Result{
		T: t, F: F, Rate: rate, Residual: residual, Iter: iter,
		Ks: p.Ks, Psi: p.Psi, DTheta: p.DTheta,
	}
	rememberEval(result)
	return result, nil
}

func RateLimit(p Params, t float64) float64 {
	if t <= 0 {
		return InitialRate(p)
	}
	err := ValidateParams(p)
	if err != nil {
		return 0
	}
	return p.Ks * (1 + p.Psi*p.DTheta/(p.Ks*t))
}

func AsymptoticRate(p Params) float64 {
	return p.Ks
}

func RateRatio(p Params, t float64) float64 {
	if t <= 0 {
		return InitialRateCap
	}
	F := p.Ks * t
	return 1 + p.Psi*p.DTheta/F
}

func FGreaterThanKsT(p Params, t float64) bool {
	F := p.Ks * t
	return F > 0
}

func ApproxInitialF(p Params, t float64) float64 {
	if t == 0 {
		return 0
	}
	term := p.Psi * p.DTheta
	return p.Ks*t + term*math.Log(1+p.Ks*t/term)
}
