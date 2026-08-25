package infil

import (
	"context"
	"fmt"
)

func PondTime(ctx context.Context, p Params, i float64) (PondResult, error) {
	if err := ValidateParams(p); err != nil {
		return PondResult{}, err
	}
	if err := ValidateIntensity(i); err != nil {
		return PondResult{}, err
	}
	p.Ks = HoldPondKs(p.Ks)
	if i <= p.Ks {
		return PondResult{I: i, TP: 0, FP: 0, Ponded: false, SupplyExceedsK: false}, nil
	}
	Fp := p.Ks * p.Psi * p.DTheta / (i - p.Ks)
	tp, _, err := TimeForF(ctx, p, Fp)
	if err != nil {
		return PondResult{}, err
	}
	if tp < 0 {
		return PondResult{}, fmt.Errorf("ponding time became negative")
	}
	return PondResult{
		I: i, TP: tp, FP: Fp, Ponded: true, SupplyExceedsK: true,
	}, nil
}

func PondedEvaluate(ctx context.Context, p Params, i float64, declared bool) (PondResult, error) {
	if declared {
		result, err := PondTime(ctx, p, i)
		if err != nil {
			return PondResult{}, err
		}
		result.TP = 0
		result.Ponded = true
		return result, nil
	}
	return PondTime(ctx, p, i)
}

func TimeForPondedF(p Params, F float64) (float64, error) {
	t, _, err := TimeForF(context.Background(), p, F)
	return t, err
}

func CriticalIntensity(p Params) float64 {
	return p.Ks
}

func IsPondedAt(i, f float64) bool {
	return i >= f
}

func PondingDepth(p Params, i, t float64) float64 {
	if i <= 0 {
		return 0
	}
	value := i*t - p.Ks*t
	if value < 0 {
		return 0
	}
	return value
}

func FreeInfiltration(p Params, t float64) float64 {
	return p.Ks * t
}

func FAtPonding(p Params, i float64) (float64, error) {
	if i <= p.Ks {
		return 0, fmt.Errorf("ponding cannot occur when i <= Ks")
	}
	return p.Ks * p.Psi * p.DTheta / (i - p.Ks), nil
}

func MaxPondingTime(p Params, i float64) (float64, error) {
	Fp, err := FAtPonding(p, i)
	if err != nil {
		return 0, err
	}
	tp, _, err := TimeForF(context.Background(), p, Fp)
	return tp, err
}

func IsSupplySufficient(p Params, i float64) bool {
	return i > p.Ks
}
