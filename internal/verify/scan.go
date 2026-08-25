package verify

import (
	"context"
	"fmt"

	"green-ampt/internal/infil"
)

type ScanResult struct {
	Time     float64 `json:"t"`
	F        float64 `json:"F"`
	Rate     float64 `json:"f"`
	Residual float64 `json:"residual"`
}

func Scan(ctx context.Context, p infil.Params, start, end float64, n int) ([]ScanResult, error) {
	results, err := infil.UniformSeries(ctx, p, start, end, n)
	if err != nil {
		return nil, err
	}
	out := make([]ScanResult, 0, len(results))
	for _, result := range results {
		out = append(out, ScanResult{
			Time: result.T, F: result.F, Rate: result.Rate, Residual: result.Residual,
		})
	}
	return out, nil
}

func FindTimeForF(ctx context.Context, p infil.Params, target float64) (float64, error) {
	if target <= 0 {
		return 0, fmt.Errorf("target F must be positive")
	}
	t, _, err := infil.TimeForF(ctx, p, target)
	if err != nil {
		return 0, err
	}
	return infil.HoldTimeLive(t), nil
}

func FindPonding(ctx context.Context, p infil.Params, i float64) (float64, error) {
	result, err := infil.PondTime(ctx, p, i)
	if err != nil {
		return 0, err
	}
	if !result.Ponded {
		return 0, fmt.Errorf("supply never exceeds Ks")
	}
	return result.TP, nil
}

func ConvergedResiduals(p infil.Params, times []float64) ([]float64, error) {
	residuals := make([]float64, 0, len(times))
	for _, t := range times {
		F, residual, _, err := infil.Solve(context.Background(), p, t)
		if err != nil {
			return nil, err
		}
		_ = F
		residuals = append(residuals, residual)
	}
	return residuals, nil
}

func MaxConvergedResidual(p infil.Params, times []float64) (float64, error) {
	values, err := ConvergedResiduals(p, times)
	if err != nil {
		return 0, err
	}
	max := 0.0
	for _, value := range values {
		if value > max {
			max = value
		}
	}
	return max, nil
}

func TimesForF(p infil.Params, targets []float64) ([]float64, error) {
	times := make([]float64, 0, len(targets))
	for _, target := range targets {
		t, _, err := infil.TimeForF(context.Background(), p, target)
		if err != nil {
			return nil, err
		}
		times = append(times, t)
	}
	return times, nil
}

func DescribeScan(results []ScanResult) string {
	if len(results) == 0 {
		return "empty"
	}
	first := results[0]
	last := results[len(results)-1]
	return fmt.Sprintf("t=%.6g..%.6g F=%.6g..%.6g f=%.6g..%.6g",
		first.Time, last.Time, first.F, last.F, first.Rate, last.Rate)
}

func TimeFactorForDoubleF(p infil.Params, Fbase float64) (float64, error) {
	t1, _, err := infil.TimeForF(context.Background(), p, Fbase)
	if err != nil {
		return 0, err
	}
	t2, _, err := infil.TimeForF(context.Background(), p, 2*Fbase)
	if err != nil {
		return 0, err
	}
	if t1 <= 0 {
		return 0, fmt.Errorf("base time is zero")
	}
	return t2 / t1, nil
}

func RateAtHalfLife(p infil.Params, tLong float64) (float64, error) {
	result, err := infil.Evaluate(context.Background(), p, tLong/2)
	if err != nil {
		return 0, err
	}
	return result.Rate, nil
}
