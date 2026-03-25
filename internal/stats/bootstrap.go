package stats

import (
	"math/rand"
)

// Bootstrap draws nResamples bootstrap samples from data, applies statFn to
// each, and returns a sorted slice of the resulting statistics.
// statFn receives the resampled indices (not the values themselves) so it can
// work with arbitrary data types.
func Bootstrap(n, nResamples int, rng *rand.Rand, statFn func(indices []int) float64) []float64 {
	if rng == nil {
		rng = rand.New(rand.NewSource(42))
	}
	results := make([]float64, nResamples)
	indices := make([]int, n)
	for r := 0; r < nResamples; r++ {
		for i := range indices {
			indices[i] = rng.Intn(n)
		}
		results[r] = statFn(indices)
	}
	sortFloat64(results)
	return results
}

// BootstrapCI computes a percentile bootstrap confidence interval from
// pre-sorted bootstrap distribution, at significance level alpha.
// Returns (lower, upper).
func BootstrapCI(sortedDist []float64, alpha float64) (lower, upper float64) {
	n := len(sortedDist)
	if n == 0 {
		return 0, 1
	}
	loIdx := int(alpha/2*float64(n) + 0.5)
	hiIdx := int((1-alpha/2)*float64(n)+0.5) - 1
	if loIdx < 0 {
		loIdx = 0
	}
	if hiIdx >= n {
		hiIdx = n - 1
	}
	return sortedDist[loIdx], sortedDist[hiIdx]
}

// BootstrapMeanCI computes a bootstrap percentile CI for the mean of values.
func BootstrapMeanCI(values []float64, nResamples int, alpha float64, rng *rand.Rand) (StatResult, error) {
	if len(values) == 0 {
		return StatResult{}, ErrInvalidInput
	}
	n := len(values)
	// Point estimate
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(n)

	statFn := func(indices []int) float64 {
		s := 0.0
		for _, idx := range indices {
			s += values[idx]
		}
		return s / float64(len(indices))
	}
	dist := Bootstrap(n, nResamples, rng, statFn)
	lo, hi := BootstrapCI(dist, alpha)
	return StatResult{
		Estimate: mean,
		Lower:    lo,
		Upper:    hi,
		Alpha:    alpha,
	}, nil
}

// BootstrapPassAtKCI computes a bootstrap CI for pass@k.
// successes[i] and totals[i] describe task i.
func BootstrapPassAtKCI(successes, totals []int, k, nResamples int, alpha float64, rng *rand.Rand) (StatResult, error) {
	nTasks := len(successes)
	if nTasks == 0 {
		return StatResult{}, ErrInvalidInput
	}
	estimate, err := PassAtKFromTrials(successes, totals, k)
	if err != nil {
		return StatResult{}, err
	}

	statFn := func(indices []int) float64 {
		bootSucc := make([]int, len(indices))
		bootTot := make([]int, len(indices))
		for i, idx := range indices {
			bootSucc[i] = successes[idx]
			bootTot[i] = totals[idx]
		}
		val, err := PassAtKFromTrials(bootSucc, bootTot, k)
		if err != nil {
			return 0
		}
		return val
	}

	dist := Bootstrap(nTasks, nResamples, rng, statFn)
	lo, hi := BootstrapCI(dist, alpha)
	return StatResult{
		Estimate: estimate,
		Lower:    lo,
		Upper:    hi,
		Alpha:    alpha,
	}, nil
}
