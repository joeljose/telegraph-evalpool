package stats

import (
	"errors"
	"math"
	"testing"
)

const eps = 1e-9

func approx(t *testing.T, got, want float64, label string) {
	t.Helper()
	if math.Abs(got-want) > eps {
		t.Fatalf("%s: got %.12f, want %.12f", label, got, want)
	}
}

func TestMean(t *testing.T) {
	approx(t, Mean([]float64{1, 2, 3, 4}), 2.5, "mean")
	approx(t, Mean(nil), 0, "mean of empty")
	approx(t, Mean([]float64{-1, 1}), 0, "mean of symmetric")
}

func TestStdDevIsPopulation(t *testing.T) {
	// Two ones and one zero: mean 2/3, population variance 2/9.
	approx(t, StdDev([]float64{1, 1, 0}), math.Sqrt(2.0/9.0), "stddev")

	// The saturated-champion signature: 15 benchmark cases whose self-match
	// and good answers score 1 and whose bad answers score 0. The protocol
	// records score_stddev = 0.4714 for exactly this shape, which is
	// sqrt(2/9) and not the sample (N-1) value of 0.4768.
	var scores []float64
	for i := 0; i < 15; i++ {
		scores = append(scores, 1, 1, 0)
	}
	if got := StdDev(scores); math.Abs(got-0.4714) > 5e-5 {
		t.Fatalf("champion-shaped stddev: got %.6f, want ~0.4714", got)
	}

	approx(t, StdDev([]float64{7, 7, 7}), 0, "constant sample")
	approx(t, StdDev(nil), 0, "empty sample")
}

func TestMinMax(t *testing.T) {
	if _, err := Min(nil); !errors.Is(err, ErrNoData) {
		t.Fatalf("Min(nil) error = %v, want ErrNoData", err)
	}
	if _, err := Max(nil); !errors.Is(err, ErrNoData) {
		t.Fatalf("Max(nil) error = %v, want ErrNoData", err)
	}
	lo, err := Min([]float64{3, -1, 7})
	if err != nil || lo != -1 {
		t.Fatalf("Min = %v, %v; want -1, nil", lo, err)
	}
	hi, err := Max([]float64{3, -1, 7})
	if err != nil || hi != 7 {
		t.Fatalf("Max = %v, %v; want 7, nil", hi, err)
	}
}

func TestRanksHandlesTies(t *testing.T) {
	cases := []struct {
		name string
		in   []float64
		want []float64
	}{
		{"strictly increasing", []float64{10, 20, 30}, []float64{1, 2, 3}},
		{"unsorted", []float64{30, 10, 20}, []float64{3, 1, 2}},
		{"one tied pair", []float64{10, 20, 20, 40}, []float64{1, 2.5, 2.5, 4}},
		{"all tied", []float64{5, 5, 5}, []float64{2, 2, 2}},
		{"tie at the top", []float64{1, 2, 9, 9}, []float64{1, 2, 3.5, 3.5}},
		{"triple tie", []float64{4, 4, 4, 9}, []float64{2, 2, 2, 4}},
		{"single element", []float64{42}, []float64{1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Ranks(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("length %d, want %d", len(got), len(tc.want))
			}
			for i := range got {
				approx(t, got[i], tc.want[i], "rank")
			}
		})
	}
}

func TestSpearmanHandComputed(t *testing.T) {
	t.Run("perfect positive", func(t *testing.T) {
		rho, err := Spearman([]float64{1, 2, 3, 4}, []float64{10, 20, 30, 40})
		if err != nil {
			t.Fatal(err)
		}
		approx(t, rho, 1, "rho")
	})

	t.Run("perfect negative", func(t *testing.T) {
		rho, err := Spearman([]float64{1, 2, 3, 4}, []float64{40, 30, 20, 10})
		if err != nil {
			t.Fatal(err)
		}
		approx(t, rho, -1, "rho")
	})

	t.Run("monotone but nonlinear", func(t *testing.T) {
		// Spearman is rank-based, so a monotone transform leaves it at 1
		// where Pearson would not.
		xs := []float64{1, 2, 3, 4, 5}
		ys := []float64{1, 4, 9, 16, 25}
		rho, err := Spearman(xs, ys)
		if err != nil {
			t.Fatal(err)
		}
		approx(t, rho, 1, "rho")
		if p, err := Pearson(xs, ys); err != nil || p >= 1 {
			t.Fatalf("Pearson = %.6f, %v; want strictly below 1", p, err)
		}
	})

	t.Run("one swapped pair", func(t *testing.T) {
		// d = (0, 1, -1, 0), sum d^2 = 2, n = 4:
		// rho = 1 - 6*2/(4*15) = 1 - 12/60 = 0.8
		rho, err := Spearman([]float64{1, 2, 3, 4}, []float64{1, 3, 2, 4})
		if err != nil {
			t.Fatal(err)
		}
		approx(t, rho, 0.8, "rho")
	})

	t.Run("with ties", func(t *testing.T) {
		// x ranks: 1, 2.5, 2.5, 4   y ranks: 1.5, 1.5, 3.5, 3.5
		// Centred:  -1.5, 0, 0, 1.5  and  -1, -1, 1, 1
		// cov = 1.5 + 0 + 0 + 1.5 = 3; sxx = 4.5; syy = 4
		// rho = 3 / sqrt(18) = 0.7071067811865475
		rho, err := Spearman([]float64{10, 20, 20, 40}, []float64{5, 5, 9, 9})
		if err != nil {
			t.Fatal(err)
		}
		approx(t, rho, 3/math.Sqrt(18), "rho")
	})

	t.Run("all values tied on one side", func(t *testing.T) {
		if _, err := Spearman([]float64{1, 2, 3}, []float64{7, 7, 7}); !errors.Is(err, ErrNoVariance) {
			t.Fatalf("error = %v, want ErrNoVariance", err)
		}
	})

	t.Run("length mismatch", func(t *testing.T) {
		if _, err := Spearman([]float64{1, 2}, []float64{1}); !errors.Is(err, ErrLengthMismatch) {
			t.Fatalf("error = %v, want ErrLengthMismatch", err)
		}
	})

	t.Run("too few pairs", func(t *testing.T) {
		if _, err := Spearman([]float64{1}, []float64{1}); !errors.Is(err, ErrNoData) {
			t.Fatalf("error = %v, want ErrNoData", err)
		}
	})

	t.Run("bounded", func(t *testing.T) {
		rho, err := Spearman(
			[]float64{0.9, 0.1, 0.5, 0.7, 0.2, 0.4},
			[]float64{0.8, 0.2, 0.6, 0.6, 0.1, 0.5})
		if err != nil {
			t.Fatal(err)
		}
		if rho < -1 || rho > 1 {
			t.Fatalf("rho = %.6f, outside [-1, 1]", rho)
		}
	})
}

func TestDistinctCount(t *testing.T) {
	if got := DistinctCount([]float64{1, 1, 2, 3, 3}); got != 3 {
		t.Fatalf("DistinctCount = %d, want 3", got)
	}
	if got := DistinctCount(nil); got != 0 {
		t.Fatalf("DistinctCount(nil) = %d, want 0", got)
	}
}
