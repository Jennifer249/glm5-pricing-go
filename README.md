# glm5-pricing-go

Lightweight Go helpers for calculating token costs, prompt-cache savings, and monthly API budgets for GLM 5.3 workloads.

For the full tier breakdown, cached-input discounts, and updated rates, see the [GLM 5.3 Pricing](https://glm5.app/blog/glm-5-3-pricing) guide.

## Install

```bash
go get github.com/Jennifer249/glm5-pricing-go@v0.1.0
```

## Usage

```go
rate := glm5pricing.RateCard{
    Model:            "glm-5.3",
    InputPer1M:       1.0,
    CachedInputPer1M: 0.2,
    OutputPer1M:      3.0,
}
cost := glm5pricing.EstimateCost(rate, glm5pricing.Usage{
    InputTokens:       500_000,
    CachedInputTokens: 200_000,
    OutputTokens:      100_000,
})
```

## License

MIT
