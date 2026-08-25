package verify

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"green-ampt/internal/infil"
)

type Table struct {
	Times []float64 `json:"times"`
	F     []float64 `json:"F"`
	Rate  []float64 `json:"rate"`
}

func BuildTable(ctx context.Context, p infil.Params, times []float64) (Table, error) {
	table := Table{Times: append([]float64(nil), times...)}
	for _, t := range times {
		result, err := infil.Evaluate(ctx, p, t)
		if err != nil {
			return Table{}, err
		}
		table.F = append(table.F, result.F)
		table.Rate = append(table.Rate, result.Rate)
	}
	return table, nil
}

func UniformTable(ctx context.Context, p infil.Params, start, end float64, n int) (Table, error) {
	if n <= 1 || end <= start {
		return Table{}, fmt.Errorf("invalid table range")
	}
	times := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		times = append(times, start+float64(i)*(end-start)/float64(n-1))
	}
	return BuildTable(ctx, p, times)
}

func SaveCSV(path string, table Table) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"t", "F", "f"}); err != nil {
		return err
	}
	for i := range table.Times {
		record := []string{
			strconv.FormatFloat(table.Times[i], 'g', -1, 64),
			strconv.FormatFloat(table.F[i], 'g', -1, 64),
			strconv.FormatFloat(table.Rate[i], 'g', -1, 64),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func LoadCSV(path string) (Table, error) {
	file, err := os.Open(path)
	if err != nil {
		return Table{}, err
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return Table{}, err
	}
	table := Table{}
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) != 3 {
			return Table{}, fmt.Errorf("row %d has %d columns", i, len(record))
		}
		t, _ := strconv.ParseFloat(record[0], 64)
		f, _ := strconv.ParseFloat(record[1], 64)
		r, _ := strconv.ParseFloat(record[2], 64)
		table.Times = append(table.Times, t)
		table.F = append(table.F, f)
		table.Rate = append(table.Rate, r)
	}
	return table, nil
}

func FormatTable(table Table) string {
	out := fmt.Sprintf("%10s %12s %12s\n", "t", "F", "f")
	for i := range table.Times {
		out += fmt.Sprintf("%10.4g %12.6g %12.6g\n", table.Times[i], table.F[i], table.Rate[i])
	}
	return out
}

func TableSummary(table Table) string {
	if len(table.F) == 0 {
		return "empty"
	}
	first := table.F[0]
	last := table.F[len(table.F)-1]
	return fmt.Sprintf("F: %.6g -> %.6g, rate: %.6g -> %.6g",
		first, last, table.Rate[0], table.Rate[len(table.Rate)-1])
}

func MaxAbsResidual(table Table) float64 {
	max := 0.0
	for _, f := range table.F {
		if f > max {
			max = f
		}
	}
	return max
}

func TotalF(table Table) float64 {
	if len(table.F) == 0 {
		return 0
	}
	return table.F[len(table.F)-1]
}

func RateRange(table Table) float64 {
	if len(table.Rate) == 0 {
		return 0
	}
	return table.Rate[0] - table.Rate[len(table.Rate)-1]
}
