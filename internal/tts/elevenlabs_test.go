package tts

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Cloverhound/prompt-tools-cli/internal/provider"
)

const testVoiceID = "EXAVITQu4vr4xnSDxMaL"

// elevenLabsRequest runs Synthesize against a local server and returns the JSON body it sent.
func elevenLabsRequest(t *testing.T, req *provider.TTSRequest) map[string]any {
	t.Helper()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/text-to-speech/"+testVoiceID {
			http.NotFound(w, r)
			return
		}
		json.NewDecoder(r.Body).Decode(&body)
		w.Write(make([]byte, 320))
	}))
	t.Cleanup(srv.Close)

	e := &ElevenLabsTTS{apiKey: "test", endpoint: srv.URL}
	if req.Voice == "" {
		req.Voice = testVoiceID
	}
	if req.SampleRate == 0 {
		req.SampleRate = 16000
	}
	if _, err := e.Synthesize(req); err != nil {
		t.Fatal(err)
	}
	return body
}

func settings(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	s, ok := body["voice_settings"].(map[string]any)
	if !ok {
		t.Fatalf("voice_settings missing: %v", body)
	}
	return s
}

func ptr(f float64) *float64 { return &f }

func TestElevenLabsDefaultsToV4(t *testing.T) {
	body := elevenLabsRequest(t, &provider.TTSRequest{Text: "Hi"})
	if body["model_id"] != "eleven_v4" {
		t.Errorf("model_id = %v, want eleven_v4", body["model_id"])
	}
	s := settings(t, body)
	if s["stability"] != 0.5 || s["similarity_boost"] != 0.75 {
		t.Errorf("voice_settings = %v, want stability 0.5, similarity_boost 0.75", s)
	}
	if _, ok := body["language_code"]; ok {
		t.Errorf("language_code sent without --language: %v", body["language_code"])
	}
}

func TestElevenLabsVoiceSettingsOverride(t *testing.T) {
	body := elevenLabsRequest(t, &provider.TTSRequest{Text: "Hi", Stability: ptr(0), Similarity: ptr(0.9)})
	s := settings(t, body)
	if s["stability"] != 0.0 || s["similarity_boost"] != 0.9 {
		t.Errorf("voice_settings = %v, want stability 0, similarity_boost 0.9", s)
	}
}

func TestElevenLabsLanguageCode(t *testing.T) {
	body := elevenLabsRequest(t, &provider.TTSRequest{Text: "Bonjour", LanguageCode: "fr-FR"})
	if body["language_code"] != "fr" {
		t.Errorf("language_code = %v, want fr", body["language_code"])
	}

	body = elevenLabsRequest(t, &provider.TTSRequest{Text: "Bonjour", LanguageCode: "fr-FR", Model: "eleven_multilingual_v2"})
	if _, ok := body["language_code"]; ok {
		t.Errorf("language_code sent to eleven_multilingual_v2: %v", body["language_code"])
	}
}

func TestElevenLabsSSMLSentAsText(t *testing.T) {
	body := elevenLabsRequest(t, &provider.TTSRequest{SSML: `<speak>Hello<break time="1s"/>world</speak>`})
	if body["text"] != "Hello... world" {
		t.Errorf("text = %q, want %q", body["text"], "Hello... world")
	}
}
