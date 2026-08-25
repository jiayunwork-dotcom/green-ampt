package infil

import (
	"fmt"
	"math"
)

func ValidateParams(p Params) error {
	if p.Ks <= 0 {
		return fmt.Errorf("Ks must be positive, got %g", p.Ks)
	}
	if p.Psi <= 0 {
		return fmt.Errorf("psi must be positive, got %g", p.Psi)
	}
	if p.DTheta <= 0 || p.DTheta > 1 {
		return fmt.Errorf("dtheta must be in (0,1], got %g", p.DTheta)
	}
	if !finite(p.Ks) || !finite(p.Psi) || !finite(p.DTheta) {
		return fmt.Errorf("soil parameters must be finite")
	}
	return nil
}

func ValidateTime(t float64) error {
	if t < 0 {
		return fmt.Errorf("t must be non-negative, got %g", t)
	}
	if !finite(t) {
		return fmt.Errorf("t must be finite")
	}
	return nil
}

func ValidateIntensity(i float64) error {
	if i < 0 {
		return fmt.Errorf("rainfall intensity i must be non-negative, got %g", i)
	}
	if !finite(i) {
		return fmt.Errorf("rainfall intensity must be finite")
	}
	return nil
}

func ValidateRequest(req Request) error {
	if err := ValidateParams(req.Params); err != nil {
		return err
	}
	return ValidateTime(req.T)
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func requirePositive(value float64, name string) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive, got %g", name, value)
	}
	return nil
}

func requireNonNegative(value float64, name string) error {
	if value < 0 {
		return fmt.Errorf("%s must be non-negative, got %g", name, value)
	}
	return nil
}

func requireUnitInterval(value float64, name string) error {
	if value <= 0 || value > 1 {
		return fmt.Errorf("%s must be in (0,1], got %g", name, value)
	}
	return nil
}

func requireFinite(value float64, name string) error {
	if !finite(value) {
		return fmt.Errorf("%s must be finite", name)
	}
	return nil
}
