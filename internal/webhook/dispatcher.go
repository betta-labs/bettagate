package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	domainWebhook "github.com/betta-labs/bettagate/internal/domain/webhook"
	"github.com/betta-labs/bettagate/internal/provider"
)

type Dispatcher interface {
	Dispatch(evt *domainWebhook.WebhookEvent)
	RegisterEndpoint(ep *domainWebhook.WebhookEndpoint)
	Endpoints() []*domainWebhook.WebhookEndpoint
}

type AsyncDispatcher struct {
	mu         sync.RWMutex
	endpoints  []*domainWebhook.WebhookEndpoint
	evtChan    chan *domainWebhook.WebhookEvent
	httpClient *http.Client
}

func NewAsyncDispatcher() *AsyncDispatcher {
	d := &AsyncDispatcher{
		endpoints:  make([]*domainWebhook.WebhookEndpoint, 0),
		evtChan:    make(chan *domainWebhook.WebhookEvent, 1000),
		httpClient: provider.GetSharedHTTPClient(),
	}

	go d.startWorker()
	return d
}

func (d *AsyncDispatcher) RegisterEndpoint(ep *domainWebhook.WebhookEndpoint) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if ep != nil && ep.Status == "active" {
		d.endpoints = append(d.endpoints, ep)
	}
}

func (d *AsyncDispatcher) Endpoints() []*domainWebhook.WebhookEndpoint {
	d.mu.RLock()
	defer d.mu.RUnlock()
	list := make([]*domainWebhook.WebhookEndpoint, len(d.endpoints))
	copy(list, d.endpoints)
	return list
}

func (d *AsyncDispatcher) Dispatch(evt *domainWebhook.WebhookEvent) {
	if evt == nil {
		return
	}
	if evt.EventID == "" {
		evt.EventID = fmt.Sprintf("evt-%d", time.Now().UnixNano())
	}
	if evt.Timestamp.IsZero() {
		evt.Timestamp = time.Now().UTC()
	}

	select {
	case d.evtChan <- evt:
	default:
		// Drop event if queue full to preserve data plane zero latency
	}
}

func (d *AsyncDispatcher) startWorker() {
	for evt := range d.evtChan {
		endpoints := d.Endpoints()
		for _, ep := range endpoints {
			if d.isSubscribed(ep, evt.EventType) {
				go d.deliverWithRetry(ep, evt)
			}
		}
	}
}

func (d *AsyncDispatcher) isSubscribed(ep *domainWebhook.WebhookEndpoint, eventType string) bool {
	if ep.Status != "active" {
		return false
	}
	for _, ev := range ep.Events {
		if ev == "*" || ev == eventType {
			return true
		}
	}
	return false
}

func (d *AsyncDispatcher) deliverWithRetry(ep *domainWebhook.WebhookEndpoint, evt *domainWebhook.WebhookEvent) {
	payloadBytes, err := json.Marshal(evt)
	if err != nil {
		return
	}

	sig := generateHMACSignature(payloadBytes, ep.Secret)

	backoffs := []time.Duration{500 * time.Millisecond, 1 * time.Second, 2 * time.Second}
	for attempt := 0; attempt <= len(backoffs); attempt++ {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, ep.URL, bytes.NewReader(payloadBytes))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "BettaGate-Webhook-Dispatcher/0.1.0")
		if sig != "" {
			req.Header.Set("X-BettaGate-Signature", "sha256="+sig)
		}

		resp, err := d.httpClient.Do(req)
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			resp.Body.Close()
			return // Success
		}
		if resp != nil {
			resp.Body.Close()
		}

		if attempt < len(backoffs) {
			time.Sleep(backoffs[attempt])
		}
	}
}

func generateHMACSignature(payload []byte, secret string) string {
	if secret == "" {
		return ""
	}
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}
