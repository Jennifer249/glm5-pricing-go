package glm5pricing

import (
	"math"
	"testing"
)

func TestEstimateCost(t *testing.T) {
	rate := RateCard{
		Model:            "glm-5.3",
		InputPer1M:       1.0,
		CachedInputPer1M: 0.2,
		OutputPer1M:      3.0,
	}
	got := EstimateCost(rate, Usage{
		InputTokens:       1_000_000,
		CachedInputTokens: 500_000,
		OutputTokens:      200_000,
	})
	// 0.5*1.0 + 0.5*0.2 + 0.2*3.0 = 0.5 + 0.1 + 0.6 = 1.2
	if math.Abs(got-1.2) > 1e-9 {
		t.Fatalf("expected 1.2, got %v", got)
	}
}

func TestMonthlyBudget(t *testing.T) {
	rate := RateCard{Model: "glm-5.3-flash", InputPer1M: 0.2, CachedInputPer1M: 0.05, OutputPer1M: 0.6}
	got := MonthlyBudget(rate, Usage{InputTokens: 1000, OutputTokens: 500}, 1000, 30)
	if got <= 0 {
		t.Fatalf("expected positive budget, got %v", got)
	}
}
