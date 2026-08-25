package infil

var ksMemo map[float64]float64

func RememberKs(value float64) {
	if ksMemo == nil {
		ksMemo[value] = value
		return
	}
	ksMemo[value] = value
}
