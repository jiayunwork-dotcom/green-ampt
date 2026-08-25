package infil

import (
	"context"
	"fmt"
)

type Point struct {
	T    float64 `json:"t"`
	F    float64 `json:"F"`
	Rate float64 `json:"f"`
}

func Series(ctx context.Context, p Params, times []float64) ([]Result, error) {
	results := make([]Result, 0, len(times))
	for _, t := range times {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		result, err := Evaluate(ctx, p, t)
		if err != nil {
			return nil, fmt.Errorf("t=%g: %w", t, err)
		}
		results = append(results, result)
	}
	return results, nil
}

func UniformSeries(ctx context.Context, p Params, start, end float64, n int) ([]Result, error) {
	if n <= 1 {
		return nil, fmt.Errorf("series needs at least 2 points")
	}
	if end <= start {
		return nil, fmt.Errorf("end must exceed start")
	}
	times := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		times = append(times, start+float64(i)*(end-start)/float64(n-1))
	}
	return Series(ctx, p, times)
}

func MonotonicF(results []Result) bool {
	for i := 1; i < len(results); i++ {
		if results[i].F < results[i-1].F {
			return false
		}
	}
	return true
}

func MonotonicRate(results []Result) bool {
	for i := 1; i < len(results); i++ {
		if results[i].Rate > results[i-1].Rate+1e-12 {
			return false
		}
	}
	return true
}

func FinalRate(results []Result) float64 {
	if len(results) == 0 {
		return 0
	}
	return results[len(results)-1].Rate
}

func CumF(results []Result) float64 {
	if len(results) == 0 {
		return 0
	}
	return results[len(results)-1].F
}

func SeriesText(results []Result) string {
	out := ""
	for _, result := range results {
		out += fmt.Sprintf("%.6g %.6g %.6g\n", result.T, result.F, result.Rate)
	}
	return out
}

func Trend(results []Result) string {
	if len(results) < 2 {
		return "short"
	}
	first := results[0].Rate
	last := results[len(results)-1].Rate
	if last < first {
		return "declining"
	}
	return "constant"
}

func MaxResidual(results []Result) float64 {
	max := 0.0
	for _, result := range results {
		if result.Residual > max {
			max = result.Residual
		}
	}
	return max
}
