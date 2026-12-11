package stt

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Cloverhound/prompt-tools-cli/internal/provider"
)

// fakeAssemblyAI serves upload and transcript creation, and answers each status poll with the next
// handler in polls (the last one repeats).
func fakeAssemblyAI(t *testing.T, created *map[string]any, polls ...http.HandlerFunc) (*AssemblyAISTT, *int32) {
	t.Helper()
	var pollCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/upload":
			json.NewEncoder(w).Encode(map[string]string{"upload_url": "https://example.invalid/audio"})
		case r.Method == "POST" && r.URL.Path == "/transcript":
			if created != nil {
				json.NewDecoder(r.Body).Decode(created)
			}
			json.NewEncoder(w).Encode(map[string]string{"id": "tx1", "status": "queued"})
		case r.Method == "GET" && r.URL.Path == "/transcript/tx1":
			n := int(atomic.AddInt32(&pollCount, 1)) - 1
			if n >= len(polls) {
				n = len(polls) - 1
			}
			polls[n](w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return &AssemblyAISTT{apiKey: "test", endpoint: srv.URL, pollInterval: time.Millisecond}, &pollCount
}

func completed(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]any{
		"status": "completed", "text": "hello", "speech_model_used": "universal-2",
	})
}

func audioFile(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "a.wav")
	if err := os.WriteFile(p, []byte("RIFF"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// transcribeWithin fails the test instead of hanging when Transcribe never returns.
func transcribeWithin(t *testing.T, a *AssemblyAISTT, req *provider.STTRequest) (*provider.TranscriptionResult, error) {
	t.Helper()
	type out struct {
		res *provider.TranscriptionResult
		err error
	}
	ch := make(chan out, 1)
	go func() {
		res, err := a.Transcribe(req)
		ch <- out{res, err}
	}()
	select {
	case o := <-ch:
		return o.res, o.err
	case <-time.After(3 * time.Second):
		t.Fatal("Transcribe did not return")
		return nil, nil
	}
}

func TestAssemblyAIPhrasesSentAsKeytermsOnUniversal2(t *testing.T) {
	var body map[string]any
	a, _ := fakeAssemblyAI(t, &body, completed)

	_, err := transcribeWithin(t, a, &provider.STTRequest{
		AudioFile: audioFile(t), Model: "universal-2", Phrases: []string{"Webex", "UCCX"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := body["word_boost"]; ok {
		t.Errorf("word_boost sent: %v", body["word_boost"])
	}
	terms, _ := body["keyterms_prompt"].([]any)
	if len(terms) != 2 {
		t.Errorf("keyterms_prompt = %v, want [Webex UCCX]", body["keyterms_prompt"])
	}
}

func TestAssemblyAIPollStopsOnHTTPError(t *testing.T) {
	a, _ := fakeAssemblyAI(t, nil, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"Invalid API key"}`))
	})

	_, err := transcribeWithin(t, a, &provider.STTRequest{AudioFile: audioFile(t)})
	if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "Invalid API key") {
		t.Fatalf("err = %v, want a 401 error carrying the API message", err)
	}
}

func TestAssemblyAIPollRetriesAfterRateLimit(t *testing.T) {
	a, polls := fakeAssemblyAI(t, nil,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		},
		completed,
	)

	res, err := transcribeWithin(t, a, &provider.STTRequest{AudioFile: audioFile(t)})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "hello" || atomic.LoadInt32(polls) != 2 {
		t.Errorf("text %q after %d polls, want \"hello\" after 2", res.Text, *polls)
	}
}
