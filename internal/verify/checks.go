package verify

import (
	"context"
	"fmt"
	"math"

	"green-ampt/internal/infil"
)

type Check struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func CheckResidual(ctx context.Context, p infil.Params, t float64) Check {
	F, residual, _, err := infil.Solve(ctx, p, t)
	if err != nil {
		return Check{Name: "residual", OK: false, Message: err.Error()}
	}
	scale := math.Max(1, math.Abs(p.Ks*t))
	ok := math.Abs(residual) <= 1e-8*scale
	return Check{
		Name:    "residual",
		OK:      ok,
		Message: fmt.Sprintf("t=%.6g F=%.6g residual=%.3g", t, F, residual),
	}
}

func CheckFMonotonic(ctx context.Context, p infil.Params) Check {
	results, err := infil.UniformSeries(ctx, p, 60, 86400, 9)
	if err != nil {
		return Check{Name: "monotonic-F", OK: false, Message: err.Error()}
	}
	ok := infil.MonotonicF(results)
	return Check{
		Name:    "monotonic-F",
		OK:      ok,
		Message: fmt.Sprintf("first=%.6g last=%.6g", results[0].F, results[len(results)-1].F),
	}
}

func CheckRateAsymptotic(ctx context.Context, p infil.Params) Check {
	results, err := infil.UniformSeries(ctx, p, 60, 86400*30, 8)
	if err != nil {
		return Check{Name: "rate-asymptotic", OK: false, Message: err.Error()}
	}
	last := results[len(results)-1].Rate
	excess := (last - p.Ks) / p.Ks
	ok := excess < 0.05
	return Check{
		Name:    "rate-asymptotic",
		OK:      ok,
		Message: fmt.Sprintf("rate=%.6g Ks=%.6g excess=%.3g", last, p.Ks, excess),
	}
}

func CheckKsOrder(ctx context.Context, low, high infil.Params, t float64) Check {
	F1, _, _, err := infil.Solve(ctx, low, t)
	if err != nil {
		return Check{Name: "ks-order", OK: false, Message: err.Error()}
	}
	F2, _, _, err := infil.Solve(ctx, high, t)
	if err != nil {
		return Check{Name: "ks-order", OK: false, Message: err.Error()}
	}
	ok := F2 > F1
	return Check{
		Name:    "ks-order",
		OK:      ok,
		Message: fmt.Sprintf("low=%.6g high=%.6g", F1, F2),
	}
}

func CheckPsiOrder(ctx context.Context, low, high infil.Params, t float64) Check {
	F1, _, _, err := infil.Solve(ctx, low, t)
	if err != nil {
		return Check{Name: "psi-order", OK: false, Message: err.Error()}
	}
	F2, _, _, err := infil.Solve(ctx, high, t)
	if err != nil {
		return Check{Name: "psi-order", OK: false, Message: err.Error()}
	}
	ok := F2 > F1
	return Check{
		Name:    "psi-order",
		OK:      ok,
		Message: fmt.Sprintf("low=%.6g high=%.6g", F1, F2),
	}
}

func CheckZeroTime(ctx context.Context, p infil.Params) Check {
	result, err := infil.Evaluate(ctx, p, 0)
	if err != nil {
		return Check{Name: "zero-time", OK: false, Message: err.Error()}
	}
	ok := result.F == 0 && result.Rate > 0 && !math.IsInf(result.Rate, 0)
	return Check{
		Name:    "zero-time",
		OK:      ok,
		Message: fmt.Sprintf("F=%.6g f=%.6g", result.F, result.Rate),
	}
}

func CheckPonding(ctx context.Context, p infil.Params, i float64) Check {
	result, err := infil.PondTime(ctx, p, i)
	if err != nil {
		return Check{Name: "ponding", OK: false, Message: err.Error()}
	}
	result = infil.HoldPondLive(result)
	ok := result.Ponded && result.TP > 0
	return Check{
		Name:    "ponding",
		OK:      ok,
		Message: fmt.Sprintf("t_p=%.6g F_p=%.6g", result.TP, result.FP),
	}
}

func RunAll(ctx context.Context, p infil.Params) []Check {
	highKs := p
	highKs.Ks = p.Ks * 2
	highPsi := p
	highPsi.Psi = p.Psi * 2
	return []Check{
		CheckResidual(ctx, p, 3600),
		CheckFMonotonic(ctx, p),
		CheckRateAsymptotic(ctx, p),
		CheckKsOrder(ctx, p, highKs, 3600),
		CheckPsiOrder(ctx, p, highPsi, 600),
		CheckZeroTime(ctx, p),
		CheckPonding(ctx, p, p.Ks*3),
	}
}

func AllPass(checks []Check) bool {
	for _, check := range checks {
		if !check.OK {
			return false
		}
	}
	return true
}

func FormatChecks(checks []Check) string {
	out := ""
	for _, check := range checks {
		state := "PASS"
		if !check.OK {
			state = "FAIL"
		}
		out += fmt.Sprintf("%-18s %s %s\n", check.Name, state, check.Message)
	}
	return out
}
