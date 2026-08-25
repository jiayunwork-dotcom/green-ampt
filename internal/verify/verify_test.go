package verify

import (
	"context"
	"math"
	"testing"

	"green-ampt/internal/infil"
)

func testParams() infil.Params {
	return infil.Params{Ks: 6.94e-6, Psi: 0.11, DTheta: 0.25}
}

func TestRunAllChecksPass(t *testing.T) {
	checks := RunAll(context.Background(), testParams())
	if !AllPass(checks) {
		for _, check := range checks {
			if !check.OK {
				t.Logf("%s: %s", check.Name, check.Message)
			}
		}
		t.Fatal("not all checks pass")
	}
}

func TestBuildTable(t *testing.T) {
	table, err := UniformTable(context.Background(), testParams(), 60, 3600, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(table.Times) != 5 || len(table.F) != 5 {
		t.Fatalf("table size = %d", len(table.Times))
	}
	if table.F[0] >= table.F[len(table.F)-1] {
		t.Fatal("F not increasing")
	}
}

func TestFindTimeForF(t *testing.T) {
	F, _, _, err := infil.Solve(context.Background(), testParams(), 3600)
	if err != nil {
		t.Fatal(err)
	}
	timeValue, err := FindTimeForF(context.Background(), testParams(), F)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(timeValue-3600)/3600 > 1e-6 {
		t.Fatalf("time = %g, want 3600", timeValue)
	}
}

func TestCompareKs(t *testing.T) {
	comparison, err := CompareKs(context.Background(), testParams(), 2, 3600)
	if err != nil {
		t.Fatal(err)
	}
	if !comparison.Ordered || comparison.High <= comparison.Low {
		t.Fatalf("comparison = %+v", comparison)
	}
}

func TestComparePsi(t *testing.T) {
	comparison, err := ComparePsi(context.Background(), testParams(), 2, 600)
	if err != nil {
		t.Fatal(err)
	}
	if !comparison.Ordered {
		t.Fatalf("comparison = %+v", comparison)
	}
}

func TestScan(t *testing.T) {
	results, err := Scan(context.Background(), testParams(), 0, 7200, 6)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 6 {
		t.Fatalf("results = %d", len(results))
	}
	if DescribeScan(results) == "" {
		t.Fatal("empty description")
	}
}

func TestTimeOrdered(t *testing.T) {
	if !TimeOrdered(testParams(), 0.01, 0.02) {
		t.Fatal("larger F should take longer")
	}
}

func TestTableText(t *testing.T) {
	table, err := UniformTable(context.Background(), testParams(), 60, 3600, 4)
	if err != nil {
		t.Fatal(err)
	}
	if FormatTable(table) == "" {
		t.Fatal("empty table")
	}
}

func TestCheckSame(t *testing.T) {
	check := CheckSame(context.Background(), testParams(), 100, 100, 1e-9)
	if !check.OK {
		t.Fatalf("check = %+v", check)
	}
}

func TestFindPonding(t *testing.T) {
	tp, err := FindPonding(context.Background(), testParams(), 2e-5)
	if err != nil {
		t.Fatal(err)
	}
	if tp <= 0 {
		t.Fatalf("t_p = %g", tp)
	}
}
