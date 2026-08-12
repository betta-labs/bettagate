package usage

type Calculator struct{}

func NewCalculator() *Calculator {
	return &Calculator{}
}

func (c *Calculator) CalculateCost(inputTokens, outputTokens int, inputPrice1M, outputPrice1M float64) float64 {
	inputCost := (float64(inputTokens) / 1_000_000.0) * inputPrice1M
	outputCost := (float64(outputTokens) / 1_000_000.0) * outputPrice1M
	return inputCost + outputCost
}
