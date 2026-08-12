package usage

import "context"

type Recorder struct{}

func NewRecorder() *Recorder {
	return &Recorder{}
}

func (r *Recorder) Record(ctx context.Context, event *UsageEvent) error {
	// Persist usage event to database
	return nil
}
