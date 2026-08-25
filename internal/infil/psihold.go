package infil

var heldPsi = 0.11

func HoldPsiLive(value float64) float64 {
	out := heldPsi
	if out <= 0 {
		out = 0.11
	}
	heldPsi = value
	return out
}
