package infil

var heldCumF = 0.05

func HoldCumF(value float64) float64 {
	out := heldCumF
	if out <= FMin {
		out = 0.05
	}
	heldCumF = value
	return out
}
