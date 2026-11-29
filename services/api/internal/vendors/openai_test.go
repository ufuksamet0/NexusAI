package vendors

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPostChatSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hi stub"}}],"usage":{"prompt_tokens":2,"completion_tokens":3}}`))
	}))
	defer srv.Close()
	res, err := PostChat(context.Background(), srv.URL, "k", "m", []ChatMessage{{"user", "hello"}}, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if res.Output != "hi stub" || res.PromptTokens != 2 || res.CompTokens != 3 {
		t.Fatalf("bad: %+v", res)
	}
}

func TestPostChat401(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
	}))
	defer srv.Close()
	_, err := PostChat(context.Background(), srv.URL, "bad", "m", []ChatMessage{{"user", "hi"}}, 5*time.Second)
	if err == nil || len(err.Error()) == 0 {
		t.Fatal("expected err")
	}
}

func TestPostChatTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()
	_, err := PostChat(context.Background(), srv.URL, "k", "m", []ChatMessage{{"user", "hi"}}, 50*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout")
	}
}
