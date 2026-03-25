package stats

import (
	"math"
)

// NormalQuantile returns the z-score for the given cumulative probability p
// using the rational approximation from Abramowitz & Stegun 26.2.17.
// Accurate to ~1e-4 for 0.0001 < p < 0.9999.
func NormalQuantile(p float64) float64 {
	if p <= 0 {
		return math.Inf(-1)
	}
	if p >= 1 {
		return math.Inf(1)
	}
	if p == 0.5 {
		return 0
	}
	// Beasley-Springer-Moro approximation for probit
	a := [4]float64{2.515517, 0.802853, 0.010328, 0}
	b := [4]float64{1.432788, 0.189269, 0.001308, 0}

	sign := 1.0
	q := p
	if q > 0.5 {
		q = 1 - q
		sign = -1
	}
	t := math.Sqrt(-2.0 * math.Log(q))
	num := a[0] + t*(a[1]+t*(a[2]+t*a[3]))
	den := 1 + t*(b[0]+t*(b[1]+t*(b[2]+t*b[3])))
	return sign * (t - num/den)
}

// NormalCDF returns Φ(x), the standard normal CDF.
func NormalCDF(x float64) float64 {
	return 0.5 * math.Erfc(-x/math.Sqrt2)
}

// WilsonCI computes the Wilson score confidence interval for a proportion.
// successes: number of successes; n: total trials; alpha: significance level.
// Returns (lower, upper). For alpha=0.05 (95% CI), z≈1.96.
func WilsonCI(successes, n int, alpha float64) (lower, upper float64) {
	if n == 0 {
		return 0, 1
	}
	z := NormalQuantile(1 - alpha/2)
	phat := float64(successes) / float64(n)
	z2 := z * z
	fn := float64(n)
	center := (phat + z2/(2*fn)) / (1 + z2/fn)
	margin := z * math.Sqrt(phat*(1-phat)/fn+z2/(4*fn*fn)) / (1 + z2/fn)
	lower = math.Max(0, center-margin)
	upper = math.Min(1, center+margin)
	return
}

// ProportionCI is a convenience wrapper for 95% Wilson CI.
func ProportionCI(successes, n int) (lower, upper float64) {
	return WilsonCI(successes, n, 0.05)
}

// MeanCI computes a bootstrap-free normal approximation confidence interval
// for a population mean given the sample mean, standard deviation, and n.
func MeanCI(mean, stddev float64, n int, alpha float64) (lower, upper float64) {
	if n <= 1 {
		return mean, mean
	}
	z := NormalQuantile(1 - alpha/2)
	margin := z * stddev / math.Sqrt(float64(n))
	return mean - margin, mean + margin
}

// StatResult holds a point estimate with confidence interval.
type StatResult struct {
	Estimate float64
	Lower    float64
	Upper    float64
	Alpha    float64 // significance level
}

// IsSignificantlyBetter returns true if this result is statistically better
// than other (lower CI bound of this > upper CI bound of other).
func (r StatResult) IsSignificantlyBetter(other StatResult) bool {
	return r.Lower > other.Upper
}

// PassAtKCI computes pass@k with a Wilson-score-based confidence interval.
// It uses the pass@k point estimate as the proportion and n (total tasks) as the
// sample size for the CI computation.
func PassAtKCI(successes []int, totals []int, k int, alpha float64) (StatResult, error) {
	estimate, err := PassAtKFromTrials(successes, totals, k)
	if err != nil {
		return StatResult{}, err
	}
	// Treat pass@k as a proportion over numTasks for CI purposes.
	nTasks := len(successes)
	// Count how many tasks are "solved" at all (pass@k > 0.5 threshold proxy).
	// For CI, we use: totalSuccesses = round(estimate * nTasks), totalN = nTasks.
	approxSuccesses := int(math.Round(estimate * float64(nTasks)))
	lo, hi := WilsonCI(approxSuccesses, nTasks, alpha)
	return StatResult{
		Estimate: estimate,
		Lower:    lo,
		Upper:    hi,
		Alpha:    alpha,
	}, nil
}
