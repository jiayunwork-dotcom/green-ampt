package cli

import (
	"context"
	"fmt"

	"green-ampt/internal/infil"
)

func runInfil(args []string) int {
	fs := flagSet("infil")
	ks := fs.Float64("ks", 0, "saturated hydraulic conductivity m/s")
	psi := fs.Float64("psi", 0, "wetting front suction head m")
	dtheta := fs.Float64("dtheta", 0, "moisture deficit")
	t := fs.Float64("t", 0, "elapsed time s")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	params := infil.Params{Ks: *ks, Psi: *psi, DTheta: *dtheta}
	result, err := infil.Evaluate(context.Background(), params, *t)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func runPond(args []string) int {
	fs := flagSet("pond")
	ks := fs.Float64("ks", 0, "saturated hydraulic conductivity m/s")
	psi := fs.Float64("psi", 0, "wetting front suction head m")
	dtheta := fs.Float64("dtheta", 0, "moisture deficit")
	i := fs.Float64("i", 0, "rainfall intensity m/s")
	ponded := fs.Bool("ponded", false, "declare ponding from t=0")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	params := infil.Params{Ks: *ks, Psi: *psi, DTheta: *dtheta}
	result, err := infil.PondedEvaluate(context.Background(), params, *i, *ponded)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func runSeries(args []string) int {
	fs := flagSet("series")
	ks := fs.Float64("ks", 0, "saturated hydraulic conductivity m/s")
	psi := fs.Float64("psi", 0, "wetting front suction head m")
	dtheta := fs.Float64("dtheta", 0, "moisture deficit")
	start := fs.Float64("start", 0, "start time s")
	end := fs.Float64("end", 3600, "end time s")
	n := fs.Int("n", 11, "number of points")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	params := infil.Params{Ks: *ks, Psi: *psi, DTheta: *dtheta}
	results, err := infil.UniformSeries(context.Background(), params, *start, *end, *n)
	if err != nil {
		return fail(err)
	}
	return printJSON(results)
}

func exampleInfilText() string {
	return fmt.Sprintf("loam: ks=6.94e-6 psi=0.11 dtheta=0.25 t=3600")
}
