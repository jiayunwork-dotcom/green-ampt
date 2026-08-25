package soil

import "testing"

func TestCatalogValidation(t *testing.T) {
	if err := ValidateCatalog(); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogCount(t *testing.T) {
	if Count() != 8 {
		t.Fatalf("count = %d", Count())
	}
}

func TestLookup(t *testing.T) {
	soil, ok := Lookup("loam")
	if !ok || soil.Name != "loam" {
		t.Fatalf("lookup = %+v", soil)
	}
	if _, ok := Lookup("missing"); ok {
		t.Fatal("lookup found missing soil")
	}
}

func TestSortByKs(t *testing.T) {
	sorted := SortByKs(Catalog())
	if !IsSortedByKs(sorted) {
		t.Fatal("not sorted")
	}
}

func TestRangeFactor(t *testing.T) {
	if RangeFactor(Catalog()) <= 1 {
		t.Fatal("range factor too small")
	}
}

func TestNearest(t *testing.T) {
	soil := Nearest(Catalog(), 6.94e-6)
	if soil.Name != "loam" {
		t.Fatalf("nearest = %+v", soil)
	}
}

func TestClassify(t *testing.T) {
	if Classify(1e-4) != "sandy" {
		t.Fatal("sandy classification wrong")
	}
	if Classify(1e-8) != "clayey" {
		t.Fatal("clayey classification wrong")
	}
}

func TestIsCatalogComplete(t *testing.T) {
	if !IsCatalogComplete() {
		t.Fatal("catalog incomplete")
	}
}

func TestCopy(t *testing.T) {
	original := Loam()
	copied := Copy(original)
	if !Equals(original, copied) {
		t.Fatal("copy not equal")
	}
}

func TestTableText(t *testing.T) {
	if TableText(CommonSoils()) == "" {
		t.Fatal("empty table")
	}
}

func TestMedianKs(t *testing.T) {
	if MedianKs(Catalog()) <= 0 {
		t.Fatal("median not positive")
	}
}

func TestPermeabilityClass(t *testing.T) {
	if PermeabilityClass(Sand()) != "sandy" {
		t.Fatalf("sand class = %q", PermeabilityClass(Sand()))
	}
}

func TestFromParams(t *testing.T) {
	soil := FromParams("custom", Loam().Params)
	if soil.Name != "custom" || soil.Texture == "" {
		t.Fatalf("soil = %+v", soil)
	}
}
