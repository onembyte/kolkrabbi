package local

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// questions is an Ollama with this answer to /api/tags, and what it was asked.
func questions(t *testing.T, status int, tags string) (addr string, asked func() []string) {
	t.Helper()
	var mu sync.Mutex
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		switch r.URL.Path {
		case "/":
			_, _ = w.Write([]byte("Ollama is running"))
		case "/api/version":
			_, _ = w.Write([]byte(`{"version":"0.40.26"}`))
		case "/api/tags":
			w.WriteHeader(status)
			_, _ = w.Write([]byte(tags))
		case "/api/show":
			_, _ = w.Write([]byte(twoModelShows["qwen2.5-coder:7b"]))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return addrOf(server), func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(paths)
	}
}

// Who only wants to know what the models are called, or how many there are, asks one question. Each
// model was asked about before, one after the other, for up to five seconds.
func TestTheNamesOfTheModelsAreOneQuestion(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, 1, 60} {
		tags, want, _ := installed(n)
		addr, asked := questions(t, http.StatusOK, tags)
		names, err := HostModelNames(context.Background(), addr)
		if err != nil || !slices.Equal(names, want) {
			t.Errorf("%d models: %v, %v", n, names, err)
		}
		if got := asked(); !slices.Equal(got, []string{"/api/tags"}) {
			t.Errorf("%d models: asked %d questions: %v", n, len(got), got)
		}
	}
}

// An answer that is no list is not an Ollama without models.
func TestAListThatDidNotAnswerIsNotAnEmptyOne(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		status int
		tags   string
		listed bool
	}{
		{"none installed", http.StatusOK, `{"models":[]}`, true},
		{"none installed, as older ones say it", http.StatusOK, `{"models":null}`, true},
		{"it failed", http.StatusInternalServerError, `{"error":"disk"}`, false},
		{"no list", http.StatusOK, `<html>`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			addr, _ := questions(t, c.status, c.tags)
			names, err := HostModelNames(context.Background(), addr)
			if len(names) != 0 || (err == nil) != c.listed {
				t.Errorf("names = %v, %v", names, err)
			}
			if err != nil && !strings.Contains(err.Error(), addr+" ") {
				t.Errorf("the reason does not say where: %v", err)
			}
			found, err := Identify(context.Background(), addr)
			if err != nil || found.Kind != KindOllama || len(found.Models) != 0 || (found.Unlisted == nil) != c.listed {
				t.Errorf("an added endpoint: %+v, %v", found, err)
			}
		})
	}
}
