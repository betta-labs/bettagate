package streaming

import (
	"io"
	"net/http"
)

type SSEStreamer struct{}

func NewSSEStreamer() *SSEStreamer {
	return &SSEStreamer{}
}

func (s *SSEStreamer) StreamResponse(w http.ResponseWriter, src io.Reader) error {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return http.ErrNotSupported
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	_ = flusher
	return nil
}
