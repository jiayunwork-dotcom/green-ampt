package soil

import (
	"fmt"
	"math"

	"green-ampt/internal/infil"
)

type Soil struct {
	Name    string       `json:"name"`
	Params  infil.Params `json:"params"`
	Texture string       `json:"texture"`
	Notes   []string     `json:"notes,omitempty"`
}

func Sand() Soil {
	return Soil{
		Name: "sand", Texture: "sand",
		Params: infil.Params{Ks: 1.16e-4, Psi: 0.05, DTheta: 0.15},
		Notes:  []string{"fast drainage", "small suction"},
	}
}

func LoamySand() Soil {
	return Soil{
		Name: "loamy-sand", Texture: "loamy sand",
		Params: infil.Params{Ks: 5.8e-5, Psi: 0.06, DTheta: 0.18},
	}
}

func SandyLoam() Soil {
	return Soil{
		Name: "sandy-loam", Texture: "sandy loam",
		Params: infil.Params{Ks: 1.16e-5, Psi: 0.09, DTheta: 0.2},
	}
}

func Loam() Soil {
	return Soil{
		Name: "loam", Texture: "loam",
		Params: infil.Params{Ks: 6.94e-6, Psi: 0.11, DTheta: 0.25},
	}
}

func SiltLoam() Soil {
	return Soil{
		Name: "silt-loam", Texture: "silt loam",
		Params: infil.Params{Ks: 3.47e-6, Psi: 0.17, DTheta: 0.3},
	}
}

func ClayLoam() Soil {
	return Soil{
		Name: "clay-loam", Texture: "clay loam",
		Params: infil.Params{Ks: 1.39e-6, Psi: 0.21, DTheta: 0.32},
	}
}

func SiltyClay() Soil {
	return Soil{
		Name: "silty-clay", Texture: "silty clay",
		Params: infil.Params{Ks: 5.56e-7, Psi: 0.29, DTheta: 0.35},
	}
}

func Clay() Soil {
	return Soil{
		Name: "clay", Texture: "clay",
		Params: infil.Params{Ks: 1.39e-7, Psi: 0.32, DTheta: 0.38},
	}
}

func Catalog() []Soil {
	return []Soil{
		Sand(), LoamySand(), SandyLoam(), Loam(), SiltLoam(), ClayLoam(), SiltyClay(), Clay(),
	}
}

func Lookup(name string) (Soil, bool) {
	for _, soil := range Catalog() {
		if soil.Name == name {
			return soil, true
		}
	}
	return Soil{}, false
}

func Validate(soil Soil) error {
	if soil.Name == "" {
		return fmt.Errorf("soil name is empty")
	}
	return infil.ValidateParams(soil.Params)
}

func Summary(soil Soil) string {
	return fmt.Sprintf(
		"%s: Ks=%.4g m/s Psi=%.4g m dTheta=%.4g",
		soil.Name, soil.Params.Ks, soil.Params.Psi, soil.Params.DTheta,
	)
}

func SortByKs(soils []Soil) []Soil {
	out := append([]Soil(nil), soils...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Params.Ks > out[j-1].Params.Ks; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func MaxKs(soils []Soil) float64 {
	max := 0.0
	for _, soil := range soils {
		if soil.Params.Ks > max {
			max = soil.Params.Ks
		}
	}
	return max
}

func MinKs(soils []Soil) float64 {
	if len(soils) == 0 {
		return 0
	}
	min := soils[0].Params.Ks
	for _, soil := range soils {
		if soil.Params.Ks < min {
			min = soil.Params.Ks
		}
	}
	return min
}

func RangeFactor(soils []Soil) float64 {
	max := MaxKs(soils)
	min := MinKs(soils)
	if min <= 0 {
		return 0
	}
	return max / min
}

func ByTexture(soils []Soil, texture string) []Soil {
	out := make([]Soil, 0)
	for _, soil := range soils {
		if soil.Texture == texture {
			out = append(out, soil)
		}
	}
	return out
}

func IsSortedByKs(soils []Soil) bool {
	for i := 1; i < len(soils); i++ {
		if soils[i].Params.Ks > soils[i-1].Params.Ks {
			return false
		}
	}
	return true
}

func Nearest(soils []Soil, ks float64) Soil {
	if len(soils) == 0 {
		return Soil{}
	}
	best := soils[0]
	bestDiff := math.Abs(best.Params.Ks - ks)
	for _, soil := range soils {
		diff := math.Abs(soil.Params.Ks - ks)
		if diff < bestDiff {
			best = soil
			bestDiff = diff
		}
	}
	return best
}

func Describe(soils []Soil) string {
	out := ""
	for _, soil := range soils {
		out += Summary(soil) + "\n"
	}
	return out
}

func CatalogNames() []string {
	names := make([]string, 0, len(Catalog()))
	for _, soil := range Catalog() {
		names = append(names, soil.Name)
	}
	return names
}

func ValidateCatalog() error {
	for _, soil := range Catalog() {
		if err := Validate(soil); err != nil {
			return fmt.Errorf("%s: %w", soil.Name, err)
		}
	}
	return nil
}

func CommonSoils() []Soil {
	return []Soil{Sand(), SandyLoam(), Loam(), ClayLoam(), Clay()}
}

func IsValidName(name string) bool {
	_, ok := Lookup(name)
	return ok
}

func Count() int {
	return len(Catalog())
}

func MaxNameLen(soils []Soil) int {
	max := 0
	for _, soil := range soils {
		if len(soil.Name) > max {
			max = len(soil.Name)
		}
	}
	return max
}

func TableText(soils []Soil) string {
	out := fmt.Sprintf("%-14s %12s %10s %10s\n", "soil", "Ks", "psi", "dtheta")
	for _, soil := range soils {
		out += fmt.Sprintf("%-14s %12.4g %10.4g %10.4g\n",
			soil.Name, soil.Params.Ks, soil.Params.Psi, soil.Params.DTheta)
	}
	return out
}

func Equals(left, right Soil) bool {
	return left.Name == right.Name && left.Params == right.Params
}

func Contains(soils []Soil, name string) bool {
	_, ok := Lookup(name)
	return ok
}

func SanitizeName(name string) string {
	if name == "" {
		return "unknown"
	}
	return name
}

func Classify(ks float64) string {
	switch {
	case ks >= 1e-4:
		return "sandy"
	case ks >= 1e-5:
		return "moderate"
	case ks >= 1e-6:
		return "slow"
	default:
		return "clayey"
	}
}

func PermeabilityClass(soil Soil) string {
	return Classify(soil.Params.Ks)
}

func RateRatioSoil(soil Soil) float64 {
	return 1 + soil.Params.Psi*soil.Params.DTheta/(soil.Params.Ks*3600)
}

func InitialCapacity(soil Soil) float64 {
	params := soil.Params
	return params.Ks * (1 + params.Psi*params.DTheta/1e-12)
}

func PondingIntensity(soil Soil) float64 {
	return soil.Params.Ks * 3
}

func RelativeSpeed(soil Soil) float64 {
	if soil.Params.Ks <= 0 {
		return 0
	}
	return 1 / soil.Params.Ks
}

func IsFinite(soil Soil) bool {
	values := []float64{soil.Params.Ks, soil.Params.Psi, soil.Params.DTheta}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

func Normalize(soil Soil) Soil {
	if soil.Params.Ks < 0 {
		soil.Params.Ks = -soil.Params.Ks
	}
	if soil.Params.Psi < 0 {
		soil.Params.Psi = -soil.Params.Psi
	}
	if soil.Params.DTheta < 0 {
		soil.Params.DTheta = -soil.Params.DTheta
	}
	return soil
}

func FromParams(name string, params infil.Params) Soil {
	return Soil{Name: name, Texture: Classify(params.Ks), Params: params}
}

func CompareTexture(left, right Soil) string {
	if left.Texture == right.Texture {
		return "same"
	}
	return left.Texture + " vs " + right.Texture
}

func MedianKs(soils []Soil) float64 {
	sorted := SortByKs(soils)
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return sorted[n/2].Params.Ks
	}
	return (sorted[n/2-1].Params.Ks + sorted[n/2].Params.Ks) / 2
}

func Copy(soil Soil) Soil {
	soil.Notes = append([]string(nil), soil.Notes...)
	return soil
}

func CatalogOK() error {
	return ValidateCatalog()
}

func SummaryAll() string {
	return Describe(Catalog())
}

func CountClass(soils []Soil, class string) int {
	count := 0
	for _, soil := range soils {
		if PermeabilityClass(soil) == class {
			count++
		}
	}
	return count
}

func IsCatalogComplete() bool {
	return len(Catalog()) == 8 && ValidateCatalog() == nil
}
