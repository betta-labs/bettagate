package usage

type UsageEvent struct {
	OrgID            string
	AppID            string
	APIKeyID         string
	ModelAlias       string
	UpstreamModel    string
	PromptTokens     int
	CompletionTokens int
	LatencyMs        int64
	Cost             float64
}

type Collector struct{}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) Collect(event *UsageEvent) {
	// Async buffer / channel emission
}
