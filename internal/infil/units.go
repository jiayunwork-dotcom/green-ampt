package infil

import "fmt"

func MmToM(value float64) float64 {
	return value / 1000
}

func MToMm(value float64) float64 {
	return value * 1000
}

func CmPerHToMPerS(value float64) float64 {
	return value / 100 / 3600
}

func MPerSToCmPerH(value float64) float64 {
	return value * 100 * 3600
}

func HoursToSeconds(value float64) float64 {
	return value * 3600
}

func SecondsToHours(value float64) float64 {
	return value / 3600
}

func FormatF(F float64) string {
	return fmt.Sprintf("%.6g m", F)
}

func FormatRate(rate float64) string {
	return fmt.Sprintf("%.6g m/s", rate)
}

func FormatTime(t float64) string {
	if t >= 3600 {
		return fmt.Sprintf("%.6g h", t/3600)
	}
	return fmt.Sprintf("%.6g s", t)
}

func CumulativeMm(F float64) float64 {
	return MToMm(F)
}

func RateMmPerH(rate float64) float64 {
	return MPerSToCmPerH(rate) * 10
}

func DisplayResult(result Result) string {
	return fmt.Sprintf("t=%s F=%s f=%s residual=%g",
		FormatTime(result.T), FormatF(result.F), FormatRate(result.Rate), result.Residual)
}

func DisplayPond(result PondResult) string {
	return fmt.Sprintf("ponded=%v t_p=%s F_p=%s", result.Ponded, FormatTime(result.TP), FormatF(result.FP))
}

func ConvertParams(p Params, unit string) Params {
	switch unit {
	case "cmh":
		p.Ks = CmPerHToMPerS(p.Ks)
	case "mmh":
		p.Ks = p.Ks / 1000 / 3600
	case "mh":
		p.Ks = p.Ks / 3600
	}
	return p
}

func UnitText(unit string) string {
	switch unit {
	case "cmh":
		return "cm/h"
	case "mmh":
		return "mm/h"
	case "mh":
		return "m/h"
	default:
		return "m/s"
	}
}
