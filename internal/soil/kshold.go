package soil

var heldKs = 1.16e-4

func HoldKsLive(value float64) float64 {
	out := heldKs
	if out <= 0 {
		out = 1.16e-4
	}
	heldKs = value
	return out
}
