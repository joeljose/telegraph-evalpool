// Package stats provides the small numeric kernel the promotion gates are
// defined in terms of: means, the population standard deviation the protocol
// reports as score_stddev, and a tie-aware Spearman rank correlation.
//
// Everything here is deliberately dependency-free and total: no function
// panics on an empty or degenerate input, and undefined results are signalled
// with an explicit error rather than a silent zero.
package stats

import (
	"errors"
	"math"
	"sort"
)

// ErrNoData is returned when a statistic is requested of an empty sample.
var ErrNoData = errors.New("stats: empty sample")

// ErrLengthMismatch is returned when two paired samples differ in length.
var ErrLengthMismatch = errors.New("stats: samples have different lengths")

// ErrNoVariance is returned when a correlation is undefined because one of
// the samples is constant.
var ErrNoVariance = errors.New("stats: sample has zero variance")

// Mean returns the arithmetic mean. It returns 0 for an empty sample.
func Mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var sum float64
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

// StdDev returns the population standard deviation (divisor N).
//
// The protocol's score_stddev field is a population statistic: a benchmark of
// 15 cases whose self-match and good answers score 1 and whose bad answers
// score 0 yields 30 ones and 15 zeros, for which the population value is
// sqrt(2/9) = 0.4714 — exactly the figure recorded against the saturated
// champions. The sample (divisor N-1) value would be 0.4768.
func StdDev(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	m := Mean(xs)
	var acc float64
	for _, x := range xs {
		d := x - m
		acc += d * d
	}
	return math.Sqrt(acc / float64(len(xs)))
}

// Min returns the smallest value, or an error for an empty sample.
func Min(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrNoData
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x < m {
			m = x
		}
	}
	return m, nil
}

// Max returns the largest value, or an error for an empty sample.
func Max(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrNoData
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m, nil
}

// Ranks returns the ascending ranks of xs, starting at 1, with tied values
// sharing the average of the ranks they span. The result is index-aligned
// with the input.
//
// For example Ranks([]float64{10, 20, 20, 40}) is [1, 2.5, 2.5, 4].
func Ranks(xs []float64) []float64 {
	n := len(xs)
	out := make([]float64, n)
	if n == 0 {
		return out
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return xs[idx[a]] < xs[idx[b]] })

	for i := 0; i < n; {
		j := i + 1
		for j < n && xs[idx[j]] == xs[idx[i]] {
			j++
		}
		// Ranks i+1 .. j span the tie; every member takes their average.
		avg := float64(i+1+j) / 2
		for k := i; k < j; k++ {
			out[idx[k]] = avg
		}
		i = j
	}
	return out
}

// Spearman returns the Spearman rank correlation coefficient of two paired
// samples.
//
// It is computed as the Pearson correlation of the average-corrected ranks,
// which is the definition that stays correct in the presence of ties; the
// familiar 1 - 6*sum(d^2)/(n^3-n) shortcut is only valid when no value
// repeats. The result lies in [-1, 1].
//
// Errors: ErrLengthMismatch for unequal lengths, ErrNoData for fewer than two
// pairs, ErrNoVariance when either sample is constant (every value tied), for
// which the coefficient is genuinely undefined rather than zero.
func Spearman(xs, ys []float64) (float64, error) {
	if len(xs) != len(ys) {
		return math.NaN(), ErrLengthMismatch
	}
	if len(xs) < 2 {
		return math.NaN(), ErrNoData
	}
	return Pearson(Ranks(xs), Ranks(ys))
}

// Pearson returns the Pearson product-moment correlation of two paired
// samples, with the same error contract as Spearman.
func Pearson(xs, ys []float64) (float64, error) {
	if len(xs) != len(ys) {
		return math.NaN(), ErrLengthMismatch
	}
	if len(xs) < 2 {
		return math.NaN(), ErrNoData
	}
	mx, my := Mean(xs), Mean(ys)
	var sxy, sxx, syy float64
	for i := range xs {
		dx, dy := xs[i]-mx, ys[i]-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 || syy == 0 {
		return math.NaN(), ErrNoVariance
	}
	r := sxy / math.Sqrt(sxx*syy)
	// Guard against a hair over 1 from floating-point accumulation.
	return math.Max(-1, math.Min(1, r)), nil
}

// DistinctCount returns how many distinct values the sample contains, which
// the gates use to decide whether a rank-agreement check is meaningful.
func DistinctCount(xs []float64) int {
	seen := make(map[float64]struct{}, len(xs))
	for _, x := range xs {
		seen[x] = struct{}{}
	}
	return len(seen)
}
