package stats

import (
	"errors"
	"math"
)

// PowerAnalysis holds the inputs and results of a power analysis.
type PowerAnalysis struct {
	BaselineRate   float64 // p1: baseline pass rate
	TreatmentRate  float64 // p2: expected treatment pass rate
	Alpha          float64 // significance level (e.g. 0.05)
	Power          float64 // desired power 1 - β (e.g. 0.80)
	RequiredN      int     // minimum samples per group
	ActualPower    float64 // power achieved with RequiredN
	EffectSize     float64 // Cohen's h
}

// CohenH computes Cohen's h effect size for two proportions.
// h = 2 * arcsin(sqrt(p2)) - 2 * arcsin(sqrt(p1))
func CohenH(p1, p2 float64) float64 {
	return 2*math.Asin(math.Sqrt(p2)) - 2*math.Asin(math.Sqrt(p1))
}

// MinSampleSize computes the minimum sample size per group for a two-proportion
// z-test given:
//   - p1: baseline pass rate
//   - p2: target pass rate
//   - alpha: significance level (one-tailed or two-tailed via zAlpha)
//   - power: desired statistical power (1-beta)
//
// Uses the formula:
//
//	n = (z_alpha + z_beta)^2 * (p1*(1-p1) + p2*(1-p2)) / (p1 - p2)^2
//
// This is the pooled standard deviation approach from Cohen (1988).
func MinSampleSize(p1, p2, alpha, power float64) (PowerAnalysis, error) {
	if p1 <= 0 || p1 >= 1 || p2 <= 0 || p2 >= 1 {
		return PowerAnalysis{}, errors.New("proportions must be in (0, 1)")
	}
	if alpha <= 0 || alpha >= 1 {
		return PowerAnalysis{}, errors.New("alpha must be in (0, 1)")
	}
	if power <= 0 || power >= 1 {
		return PowerAnalysis{}, errors.New("power must be in (0, 1)")
	}
	if math.Abs(p1-p2) < 1e-10 {
		return PowerAnalysis{}, errors.New("p1 and p2 are too close to compute sample size")
	}

	zAlpha := NormalQuantile(1 - alpha/2) // two-tailed
	zBeta := NormalQuantile(power)
	diff := p1 - p2
	numer := math.Pow(zAlpha+zBeta, 2) * (p1*(1-p1) + p2*(1-p2))
	denom := diff * diff
	nFloat := numer / denom
	n := int(math.Ceil(nFloat))

	// Compute actual power at this n
	actualPower := ComputePower(p1, p2, alpha, n)

	return PowerAnalysis{
		BaselineRate:  p1,
		TreatmentRate: p2,
		Alpha:         alpha,
		Power:         power,
		RequiredN:     n,
		ActualPower:   actualPower,
		EffectSize:    math.Abs(CohenH(p1, p2)),
	}, nil
}

// ComputePower returns the statistical power of a two-proportion z-test
// with n samples per group.
func ComputePower(p1, p2, alpha float64, n int) float64 {
	if n <= 0 {
		return 0
	}
	zAlpha := NormalQuantile(1 - alpha/2)
	se := math.Sqrt(p1*(1-p1)/float64(n) + p2*(1-p2)/float64(n))
	if se == 0 {
		return 0
	}
	diff := math.Abs(p2 - p1)
	// Power = P(|Z| > z_alpha | true diff = diff)
	// ≈ Φ(diff/se - z_alpha)
	z := diff/se - zAlpha
	return NormalCDF(z)
}

// IsSufficientSample returns true if the given n achieves at least targetPower
// for detecting the difference (p2 - p1) at significance level alpha.
func IsSufficientSample(p1, p2, alpha, targetPower float64, n int) bool {
	actual := ComputePower(p1, p2, alpha, n)
	return actual >= targetPower
}

// ZTestTwoProportions performs a two-proportion z-test.
// Returns the z-statistic and two-tailed p-value.
func ZTestTwoProportions(s1, n1, s2, n2 int) (z, pvalue float64) {
	if n1 == 0 || n2 == 0 {
		return 0, 1
	}
	p1 := float64(s1) / float64(n1)
	p2 := float64(s2) / float64(n2)
	// Pooled proportion
	pp := float64(s1+s2) / float64(n1+n2)
	se := math.Sqrt(pp * (1 - pp) * (1/float64(n1) + 1/float64(n2)))
	if se == 0 {
		if p1 == p2 {
			return 0, 1
		}
		return math.Inf(1), 0
	}
	z = (p1 - p2) / se
	// Two-tailed p-value: 2 * Φ(-|z|)
	pvalue = 2 * NormalCDF(-math.Abs(z))
	return
}

// Verdict describes whether a measured improvement is real or noise.
type Verdict string

const (
	VerdictSignificant    Verdict = "SIGNIFICANT"    // improvement is real
	VerdictInsufficient   Verdict = "INSUFFICIENT"   // not enough power to tell
	VerdictNoise          Verdict = "NOISE"          // improvement not significant
	VerdictRegression     Verdict = "REGRESSION"     // statistically worse
)

// VerdictResult holds the full statistical comparison between two runs.
type VerdictResult struct {
	Verdict       Verdict
	ZScore        float64
	PValue        float64
	BaselineCI    StatResult
	TreatmentCI   StatResult
	PowerAnalysis PowerAnalysis
	Message       string
}

// CompareRuns determines whether a treatment run is statistically better than
// a baseline run. Returns a VerdictResult with full details.
//
// baseSucc, baseN: successes and total trials for baseline
// treatSucc, treatN: successes and total trials for treatment
// alpha: significance level; minPower: required power
func CompareRuns(baseSucc, baseN, treatSucc, treatN int, alpha, minPower float64) VerdictResult {
	z, p := ZTestTwoProportions(baseSucc, baseN, treatSucc, treatN)
	baseRate := float64(baseSucc) / float64(baseN)
	treatRate := float64(treatSucc) / float64(treatN)

	baseLo, baseHi := WilsonCI(baseSucc, baseN, alpha)
	treatLo, treatHi := WilsonCI(treatSucc, treatN, alpha)

	baseCI := StatResult{Estimate: baseRate, Lower: baseLo, Upper: baseHi, Alpha: alpha}
	treatCI := StatResult{Estimate: treatRate, Lower: treatLo, Upper: treatHi, Alpha: alpha}

	var pa PowerAnalysis
	if baseRate > 0 && baseRate < 1 && treatRate > 0 && treatRate < 1 && baseRate != treatRate {
		pa, _ = MinSampleSize(baseRate, treatRate, alpha, minPower)
	}

	var v Verdict
	var msg string
	switch {
	case p < alpha && z < 0: // treatment is worse
		v = VerdictRegression
		msg = "Treatment is statistically WORSE than baseline."
	case p < alpha && z > 0:
		v = VerdictSignificant
		msg = "Improvement is statistically significant."
	case pa.RequiredN > 0 && baseN < pa.RequiredN:
		v = VerdictInsufficient
		msg = "Sample size insufficient to detect this effect with required power."
	default:
		v = VerdictNoise
		msg = "No statistically significant difference detected."
	}

	return VerdictResult{
		Verdict:       v,
		ZScore:        z,
		PValue:        p,
		BaselineCI:    baseCI,
		TreatmentCI:   treatCI,
		PowerAnalysis: pa,
		Message:       msg,
	}
}
