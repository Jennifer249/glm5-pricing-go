// Package glm5pricing provides token cost and monthly budget estimation
// helpers for GLM 5.3 API workloads with optional prompt-cache discounts.
package glm5pricing

// RateCard defines per-million-token USD pricing for a model tier.
type RateCard struct {
	Model              string
	InputPer1M         float64
	CachedInputPer1M   float64
	OutputPer1M        float64
}

// Usage captures token counts for one request or an aggregated workload.
type Usage struct {
	InputTokens       int
	CachedInputTokens int
	OutputTokens      int
}

// EstimateCost calculates the total USD cost for the given usage and rate card.
func EstimateCost(rate RateCard, u Usage) float64 {
	uncached := u.InputTokens - u.CachedInputTokens
	if uncached < 0 {
		uncached = 0
	}
	inCost := (float64(uncached) / 1_000_000.0) * rate.InputPer1M
	cachedCost := (float64(u.CachedInputTokens) / 1_000_000.0) * rate.CachedInputPer1M
	outCost := (float64(u.OutputTokens) / 1_000_000.0) * rate.OutputPer1M
	return inCost + cachedCost + outCost
}

// MonthlyBudget projects monthly spend from average daily requests and per-request usage.
func MonthlyBudget(rate RateCard, perRequest Usage, dailyRequests int, days int) float64 {
	if dailyRequests <= 0 || days <= 0 {
		return 0
	}
	return EstimateCost(rate, perRequest) * float64(dailyRequests*days)
}
