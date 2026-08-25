package infil

var heldPondKs = 1.16e-4

func HoldPondKs(value float64) float64 {
	out := heldPondKs
	if out <= 0 {
		out = 1.16e-4
	}
	heldPondKs = value
	return out
}
