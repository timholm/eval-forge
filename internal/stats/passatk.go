// Package stats implements statistical methods for evaluating agentic systems,
// including pass@k, pass^k, and related metrics.
package stats

import (
	"errors"
	"math"
)

// ErrInvalidInput is returned when function inputs are invalid.
var ErrInvalidInput = errors.New("invalid input")

// PassAtK computes the unbiased pass@k estimator from Chen et al. (2021):
//
//	pass@k = 1 - C(n-c, k) / C(n, k)
//
// where n is the total number of attempts, c is the number of correct attempts,
// and k is the number of attempts allowed. This estimator avoids float instability
// by computing the ratio incrementally.
//
// If c >= k, pass@k = 1.0 exactly (trivially true: you have enough correct samples).
// If n < k, it returns an error.
func PassAtK(n, c, k int) (float64, error) {
	if n <= 0 || c < 0 || k <= 0 {
		return 0, ErrInvalidInput
	}
	if c > n {
		return 0, ErrInvalidInput
	}
	if k > n {
		return 0, errors.New("k cannot exceed n")
	}
	if c == 0 {
		return 0.0, nil
	}
	// Compute 1 - C(n-c, k) / C(n, k) incrementally to avoid overflow.
	// C(n-c, k) / C(n, k) = product_{i=0}^{k-1} (n-c-i)/(n-i)
	result := 1.0
	for i := 0; i < k; i++ {
		numerator := float64(n - c - i)
		denominator := float64(n - i)
		if numerator < 0 {
			// n-c < k means we can always find at least one correct
			return 1.0, nil
		}
		result *= numerator / denominator
	}
	return 1.0 - result, nil
}

// PassAtKFromTrials computes pass@k from a slice of per-task boolean outcomes.
// Each element is true if the attempt succeeded. n samples are grouped into
// tasks, and for each task we compute the pass@k estimator assuming n total
// attempts with c correct, then average across tasks.
//
// trials: []bool where true = success, one entry per trial.
// n: total attempts per task (assumed same for all tasks).
// k: number of attempts allowed.
func PassAtKFromTrials(successes []int, totals []int, k int) (float64, error) {
	if len(successes) == 0 || len(totals) == 0 {
		return 0, ErrInvalidInput
	}
	if len(successes) != len(totals) {
		return 0, errors.New("successes and totals must have the same length")
	}
	sum := 0.0
	for i, c := range successes {
		n := totals[i]
		p, err := PassAtK(n, c, k)
		if err != nil {
			return 0, err
		}
		sum += p
	}
	return sum / float64(len(successes)), nil
}

// PassAtKSingle computes pass@k for a single task given a binary success slice.
// This is a convenience wrapper that counts successes automatically.
func PassAtKSingle(outcomes []bool, k int) (float64, error) {
	n := len(outcomes)
	c := 0
	for _, ok := range outcomes {
		if ok {
			c++
		}
	}
	return PassAtK(n, c, k)
}

// PassKCoverage (pass^k) computes the fraction of tasks that pass with at least
// one success across k attempts. Unlike pass@k which estimates the probability
// for a single task, pass^k measures coverage: how many tasks are solved at all.
//
// outcomes: [numTasks][numAttempts]bool
// k: number of attempts per task to consider (uses first k attempts only).
func PassKCoverage(outcomes [][]bool, k int) (float64, error) {
	if len(outcomes) == 0 {
		return 0, ErrInvalidInput
	}
	solved := 0
	for _, task := range outcomes {
		limit := k
		if limit > len(task) {
			limit = len(task)
		}
		for i := 0; i < limit; i++ {
			if task[i] {
				solved++
				break
			}
		}
	}
	return float64(solved) / float64(len(outcomes)), nil
}

// IQM computes the Interquartile Mean (IQM) of a slice of float64 values.
// IQM trims the lowest and highest 25% of values and returns the mean of the
// remainder. It is more robust to outliers than the simple mean while being
// less sensitive to distribution shape than the median.
//
// Requires at least 4 values; returns an error otherwise.
func IQM(values []float64) (float64, error) {
	if len(values) < 4 {
		return 0, errors.New("IQM requires at least 4 values")
	}
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sortFloat64(sorted)

	n := len(sorted)
	// Trim 25% from each end using fractional trimming.
	lo := 0.25 * float64(n)
	hi := 0.75 * float64(n)

	sum := 0.0
	weight := 0.0
	for i := 0; i < n; i++ {
		fi := float64(i)
		fi1 := float64(i + 1)
		// Overlap between [fi, fi1) and [lo, hi)
		start := math.Max(fi, lo)
		end := math.Min(fi1, hi)
		if end > start {
			w := end - start
			sum += w * sorted[i]
			weight += w
		}
	}
	if weight == 0 {
		return 0, errors.New("IQM weight is zero")
	}
	return sum / weight, nil
}

// sortFloat64 is a simple insertion sort (fine for small slices; stats uses it
// for bootstrapped samples which are size-bounded).
func sortFloat64(a []float64) {
	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}
