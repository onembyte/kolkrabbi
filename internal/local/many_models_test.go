package local

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// installed is the list of n models as Ollama 0.40 writes it: some 440 bytes for each.
func installed(n int) (tags string, names []string, shows map[string]string) {
	shows = map[string]string{}
	var rows []string
	for i := range n {
		name := fmt.Sprintf("qwen2.5-coder-%02d:7b-instruct-q4_K_M", i)
		names = append(names, name)
		rows = append(rows, fmt.Sprintf(`{"name":%q,"model":%q,"modified_at":"2026-12-01T10:11:12.123456789+01:00","size":4683087332,"digest":"%064x","details":{"parent_model":"","format":"gguf","family":"qwen2","families":["qwen2"],"parameter_size":"7.6B","quantization_level":"Q4_K_M","context_length":32768,"embedding_length":3584},"capabilities":["completion","tools","insert"]}`, name, name, i+1))
		shows[name] = twoModelShows["qwen2.5-coder:7b"]
	}
	return `{"models":[` + strings.Join(rows, ",") + `]}`, names, shows
}

func namesOf(models []HostModel) []string {
	var names []string
	for _, m := range models {
		names = append(names, m.Name)
	}
	return names
}

// Who has nine models or more had none of them listed: the answer was cut off after 4 KB.
func TestEveryInstalledModelIsListed(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 8, 9, 60} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			tags, names, shows := installed(n)
			server, _ := hostWithModels(t, "0.40.26", tags, shows)
			models, err := ListHostModels(context.Background(), addrOf(server), "")
			if err != nil {
				t.Fatalf("%d bytes: %v", len(tags), err)
			}
			if got := namesOf(models); strings.Join(got, ",") != strings.Join(names, ",") {
				t.Errorf("listed %d of %d: %v", len(got), n, got)
			}
			for _, m := range models {
				if !m.Tools || m.ContextLength != 32768 {
					t.Fatalf("%+v has no details", m)
				}
			}
			found, err := Identify(context.Background(), addrOf(server))
			if err != nil || strings.Join(found.Models, ",") != strings.Join(names, ",") {
				t.Errorf("an added endpoint lists %d of %d, %v", len(found.Models), n, err)
			}
		})
	}
}

// `llama3.2:latest` and `llama3.2:3b` are often one model with one digest. Each is listed by its own
// name, also when what the server said about it is remembered from the other one.
func TestTwoNamesOfOneModelAreBothListed(t *testing.T) {
	t.Parallel()
	const tags = `{"models":[
	 {"name":"llama3.2:latest","size":2019393189,"digest":"a80c4f17acd5"},
	 {"name":"llama3.2:3b","size":2019393189,"digest":"a80c4f17acd5"}]}`
	shows := map[string]string{"llama3.2:latest": twoModelShows["qwen2.5-coder:7b"], "llama3.2:3b": twoModelShows["qwen2.5-coder:7b"]}
	server, asked := hostWithModels(t, "0.40.26", tags, shows)
	cache := filepath.Join(t.TempDir(), "host.json")
	for _, when := range []string{"the first time", "from the cache"} {
		models, err := ListHostModels(context.Background(), addrOf(server), cache)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(namesOf(models), ","); got != "llama3.2:latest,llama3.2:3b" {
			t.Errorf("%s: listed %s", when, got)
		}
		for _, m := range models {
			if !m.Tools || m.Size != 2019393189 {
				t.Errorf("%s: %+v has no details", when, m)
			}
		}
	}
	if asked.Load() != 1 {
		t.Errorf("asked %d times about one model", asked.Load())
	}
}

// The window that a model runs with is read from the list of those that are loaded, however many
// there are.
func TestTheWindowIsReadFromALongList(t *testing.T) {
	t.Parallel()
	var rows []string
	for i := range 20 {
		rows = append(rows, fmt.Sprintf(`{"name":"other-%02d:7b","model":"other-%02d:7b","size":5000000000,"digest":"%064x","details":{"format":"gguf","family":"qwen2","parameter_size":"7.6B","quantization_level":"Q4_K_M"},"expires_at":"2026-12-01T10:11:12.123456789+01:00","size_vram":5000000000,"context_length":4096}`, i, i, i+1))
	}
	rows = append(rows, `{"name":"qwen2.5-coder:7b","model":"qwen2.5-coder:7b","context_length":16384}`)
	server, _, _ := windowServer(t, `{"models":[`+strings.Join(rows, ",")+`]}`, nil)
	backend := NewHostBackend(addrOf(server))
	backend.Warm(context.Background(), "qwen2.5-coder:7b")
	if got := backend.ContextWindow("qwen2.5-coder:7b"); got != 16384 {
		t.Errorf("window = %d", got)
	}
}

// Something else than Ollama can answer at the address, and without end. A part of its answer is
// not taken for all of it.
func TestAnAnswerWithoutEndIsNoAnswer(t *testing.T) {
	t.Parallel()
	for size, want := range map[int]bool{hostMaxBodyBytes: true, hostMaxBodyBytes + 1: false} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(strings.Repeat(" ", size)))
		}))
		body, ok := hostGet(context.Background(), server.Client(), server.URL)
		server.Close()
		if ok != want || (ok && len(body) != size) || (!ok && body != nil) {
			t.Errorf("%d bytes: %d read, %v", size, len(body), ok)
		}
	}
}
