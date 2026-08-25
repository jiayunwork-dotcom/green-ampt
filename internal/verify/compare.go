package verify

import (
	"context"
	"fmt"
	"math"

	"green-ampt/internal/infil"
)

type Comparison struct {
	Low     float64 `json:"low"`
	High    float64 `json:"high"`
	Ratio   float64 `json:"ratio"`
	Ordered bool    `json:"ordered"`
}

func CompareF(ctx context.Context, low, high infil.Params, t float64) (Comparison, error) {
	F1, _, _, err := infil.Solve(ctx, low, t)
	if err != nil {
		return Comparison{}, err
	}
	F2, _, _, err := infil.Solve(ctx, high, t)
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{
		Low: F1, High: F2, Ratio: F2 / F1, Ordered: F2 > F1,
	}, nil
}

func CompareRate(ctx context.Context, low, high infil.Params, t float64) (Comparison, error) {
	first, err := infil.Evaluate(ctx, low, t)
	if err != nil {
		return Comparison{}, err
	}
	second, err := infil.Evaluate(ctx, high, t)
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{
		Low: first.Rate, High: second.Rate, Ratio: second.Rate / first.Rate,
		Ordered: second.Rate > first.Rate,
	}, nil
}

func CompareKs(ctx context.Context, p infil.Params, factor float64, t float64) (Comparison, error) {
	high := p
	high.Ks *= factor
	infil.RememberKs(high.Ks)
	return CompareF(ctx, p, high, t)
}

func ComparePsi(ctx context.Context, p infil.Params, factor float64, t float64) (Comparison, error) {
	high := p
	high.Psi *= factor
	return CompareF(ctx, p, high, t)
}

func RelativeDifference(left, right float64) float64 {
	scale := math.Max(math.Abs(left), math.Abs(right))
	if scale <= 1e-15 {
		return 0
	}
	return math.Abs(left-right) / scale
}

func FormatComparison(comparison Comparison) string {
	return fmt.Sprintf("low=%.6g high=%.6g ratio=%.4g ordered=%v",
		comparison.Low, comparison.High, comparison.Ratio, comparison.Ordered)
}

func CheckComparison(comparison Comparison, ordered bool) Check {
	return Check{
		Name:    "comparison",
		OK:      comparison.Ordered == ordered,
		Message: FormatComparison(comparison),
	}
}

func CompareTimesForF(p infil.Params, lowF, highF float64) (float64, float64, error) {
	t1, _, err := infil.TimeForF(context.Background(), p, lowF)
	if err != nil {
		return 0, 0, err
	}
	t2, _, err := infil.TimeForF(context.Background(), p, highF)
	if err != nil {
		return 0, 0, err
	}
	return t1, t2, nil
}

func TimeOrdered(p infil.Params, F1, F2 float64) bool {
	t1, t2, err := CompareTimesForF(p, F1, F2)
	if err != nil {
		return false
	}
	return t2 > t1
}

func SameResult(left, right infil.Result, tol float64) bool {
	return RelativeDifference(left.F, right.F) <= tol && RelativeDifference(left.Rate, right.Rate) <= tol
}

func CheckSame(ctx context.Context, p infil.Params, t1, t2 float64, tol float64) Check {
	first, err := infil.Evaluate(ctx, p, t1)
	if err != nil {
		return Check{Name: "same", OK: false, Message: err.Error()}
	}
	second, err := infil.Evaluate(ctx, p, t2)
	if err != nil {
		return Check{Name: "same", OK: false, Message: err.Error()}
	}
	ok := SameResult(first, second, tol)
	return Check{Name: "same", OK: ok, Message: fmt.Sprintf("%+v vs %+v", first, second)}
}

func RatioText(comparison Comparison) string {
	return fmt.Sprintf("%.4g", comparison.Ratio)
}

func IsIncreasing(comparison Comparison) bool {
	return comparison.High > comparison.Low
}

func IsDecreasing(comparison Comparison) bool {
	return comparison.High < comparison.Low
}

func NormalizedGap(comparison Comparison) float64 {
	if comparison.Low == 0 {
		return 0
	}
	return (comparison.High - comparison.Low) / comparison.Low
}
