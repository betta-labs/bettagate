package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestImageGeneration_Contract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/images/generations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var payload struct {
			Model  string `json:"model"`
			Prompt string `json:"prompt"`
			Size   string `json:"size"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload.Model != "dall-e-3" || payload.Prompt != "a red fox" || payload.Size != "1024x1024" {
			t.Errorf("payload mismatch: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"created":1677652288,"data":[{"url":"https://img.example/fox.png"}]}`))
	}))
	defer srv.Close()

	client := NewClient("prov-1", "OpenAI", srv.URL, "key", nil)
	resp, err := client.ImageGeneration(context.Background(), &provider.ImageGenerationRequest{
		Model: "dall-e-3", Prompt: "a red fox", Size: "1024x1024",
	})
	if err != nil {
		t.Fatalf("ImageGeneration failed: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].URL != "https://img.example/fox.png" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestSpeech_Contract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/audio/speech" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("MP3BYTES"))
	}))
	defer srv.Close()

	client := NewClient("prov-1", "OpenAI", srv.URL, "key", nil)
	resp, err := client.Speech(context.Background(), &provider.SpeechRequest{
		Model: "tts-1", Input: "hello", Voice: "alloy",
	})
	if err != nil {
		t.Fatalf("Speech failed: %v", err)
	}
	if string(resp.Audio) != "MP3BYTES" || resp.ContentType != "audio/mpeg" {
		t.Errorf("unexpected speech response: %q %q", resp.Audio, resp.ContentType)
	}
}

func TestTranscription_Contract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/audio/transcriptions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "multipart/form-data") {
			t.Errorf("expected multipart content type, got %q", ct)
		}
		_ = r.ParseMultipartForm(10 << 20)
		if r.FormValue("model") != "whisper-1" {
			t.Errorf("model field missing: %q", r.FormValue("model"))
		}
		file, _, err := r.FormFile("file")
		if err != nil || file == nil {
			t.Errorf("file field missing: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"text":"hello world"}`))
	}))
	defer srv.Close()

	client := NewClient("prov-1", "OpenAI", srv.URL, "key", nil)
	resp, err := client.Transcription(context.Background(), &provider.AudioTranscriptionRequest{
		Model: "whisper-1", FileBytes: []byte("fake-audio"), FileName: "clip.mp3", Language: "en",
	})
	if err != nil {
		t.Fatalf("Transcription failed: %v", err)
	}
	if resp.Text != "hello world" {
		t.Errorf("unexpected transcription: %q", resp.Text)
	}
}
