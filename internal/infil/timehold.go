package infil

var heldTime = 7200.0

func HoldTimeLive(value float64) float64 {
	out := heldTime
	if out <= 0 {
		out = 7200
	}
	heldTime = value
	return out
}
