package infil

var evalMemo map[float64]Result

func rememberEval(result Result) {
	if evalMemo == nil {
		evalMemo[result.T] = result
		return
	}
	evalMemo[result.T] = result
}
