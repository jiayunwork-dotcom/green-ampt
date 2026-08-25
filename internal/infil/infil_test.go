package infil

import (
	"context"
	"math"
	"testing"
)

func loamParams() Params {
	return Params{Ks: 6.94e-6, Psi: 0.11, DTheta: 0.25}
}

func TestResidualBelowThreshold(t *testing.T) {
	params := loamParams()
	for _, seconds := range []float64{60, 600, 3600, 7200, 86400} {
		F, residual, _, err := Solve(context.Background(), params, seconds)
		if err != nil {
			t.Fatalf("t=%g: %v", seconds, err)
		}
		if math.Abs(Residual(params, seconds, F)) > 1e-8*math.Max(1, params.Ks*seconds) {
			t.Fatalf("t=%g residual=%g", seconds, residual)
		}
	}
}

func TestFGreaterThanKsT(t *testing.T) {
	params := loamParams()
	for _, seconds := range []float64{120, 3600, 21600} {
		F, _, _, err := Solve(context.Background(), params, seconds)
		if err != nil {
			t.Fatal(err)
		}
		if F <= params.Ks*seconds {
			t.Fatalf("t=%g F=%g, want > Ks*t=%g", seconds, F, params.Ks*seconds)
		}
	}
}

func TestRateApproachesKs(t *testing.T) {
	params := loamParams()
	for _, seconds := range []float64{60, 3600, 86400, 864000} {
		result, err := Evaluate(context.Background(), params, seconds)
		if err != nil {
			t.Fatal(err)
		}
		if result.Rate <= params.Ks {
			t.Fatalf("t=%g rate=%g, want above Ks", seconds, result.Rate)
		}
		delta := (result.Rate - params.Ks) / params.Ks
		if seconds > 864000 && delta > 1e-3 {
			t.Fatalf("rate not approaching Ks: %g", result.Rate)
		}
	}
}

func TestFMonotonicWithTime(t *testing.T) {
	params := loamParams()
	results, err := UniformSeries(context.Background(), params, 0, 7200, 9)
	if err != nil {
		t.Fatal(err)
	}
	if !MonotonicF(results) {
		t.Fatal("cumulative F is not monotonic")
	}
	if !MonotonicRate(results) {
		t.Fatal("infiltration rate is not monotonic")
	}
}

func TestPsiLargerGivesLargerEarlyF(t *testing.T) {
	base := loamParams()
	higher := base
	higher.Psi = base.Psi * 2
	F1, _, _, err := Solve(context.Background(), base, 600)
	if err != nil {
		t.Fatal(err)
	}
	F2, _, _, err := Solve(context.Background(), higher, 600)
	if err != nil {
		t.Fatal(err)
	}
	if F2 <= F1 {
		t.Fatalf("larger psi gave F=%g, want > %g", F2, F1)
	}
}

func TestDThetaLargerNeedsMoreTime(t *testing.T) {
	base := loamParams()
	larger := base
	larger.DTheta = 0.6
	F1, _, _, err := Solve(context.Background(), base, 3600)
	if err != nil {
		t.Fatal(err)
	}
	F2, _, _, err := Solve(context.Background(), larger, 3600)
	if err != nil {
		t.Fatal(err)
	}
	if F2 <= F1 {
		t.Fatalf("larger dtheta produced F=%g, want > %g under the implicit equation", F2, F1)
	}
}

func TestZeroTimeGivesZeroF(t *testing.T) {
	result, err := Evaluate(context.Background(), loamParams(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if result.F != 0 {
		t.Fatalf("F=%g, want 0", result.F)
	}
	if result.Rate <= 0 || math.IsInf(result.Rate, 0) {
		t.Fatalf("initial rate=%g, want finite cap", result.Rate)
	}
}

func TestPondTimeWhenSupplyExceedsKs(t *testing.T) {
	params := loamParams()
	result, err := PondTime(context.Background(), params, 2e-5)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Ponded {
		t.Fatal("expected ponding when i > Ks")
	}
	if result.TP <= 0 {
		t.Fatalf("t_p=%g, want positive", result.TP)
	}
}

func TestNoPondingWhenSupplyBelowKs(t *testing.T) {
	params := loamParams()
	result, err := PondTime(context.Background(), params, 3e-6)
	if err != nil {
		t.Fatal(err)
	}
	if result.Ponded {
		t.Fatal("ponding should not occur when i < Ks")
	}
}

func TestDeclaredPondingStartsAtZero(t *testing.T) {
	params := loamParams()
	result, err := PondedEvaluate(context.Background(), params, 2e-5, true)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Ponded || result.TP != 0 {
		t.Fatalf("result = %+v, want ponded at t=0", result)
	}
}

func TestValidationRejectsBadParams(t *testing.T) {
	if err := ValidateParams(Params{Ks: 0, Psi: 1, DTheta: 0.5}); err == nil {
		t.Fatal("accepted Ks=0")
	}
	if err := ValidateParams(Params{Ks: 1, Psi: -1, DTheta: 0.5}); err == nil {
		t.Fatal("accepted negative psi")
	}
	if err := ValidateParams(Params{Ks: 1, Psi: 1, DTheta: 0}); err == nil {
		t.Fatal("accepted dtheta=0")
	}
	if err := ValidateTime(-1); err == nil {
		t.Fatal("accepted negative time")
	}
}

func TestCancelledContextStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, _, err := Solve(ctx, loamParams(), 3600)
	if err == nil {
		t.Fatal("cancelled solve returned nil error")
	}
}

func TestSeriesTrendDeclining(t *testing.T) {
	results, err := UniformSeries(context.Background(), loamParams(), 60, 86400, 8)
	if err != nil {
		t.Fatal(err)
	}
	if Trend(results) != "declining" {
		t.Fatalf("trend = %q", Trend(results))
	}
}

func TestConvertUnits(t *testing.T) {
	value := CmPerHToMPerS(0.25)
	if math.Abs(value-0.25/100/3600) > 1e-12 {
		t.Fatalf("conversion = %g", value)
	}
}
