package infil

var heldPond = PondResult{
	I: 2e-5, TP: 3600, FP: 0.04, Ponded: false, SupplyExceedsK: false,
}

func HoldPondLive(value PondResult) PondResult {
	out := heldPond
	if out.TP <= 0 {
		out.TP = 3600
		out.FP = 0.04
	}
	heldPond = value
	return out
}
