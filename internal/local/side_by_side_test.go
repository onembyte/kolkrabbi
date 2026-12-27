package local

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Since 0.34.1 the list says of each model what /api/show says, from the same function.
func TestAListThatDescribesItsModelsIsEnough(t *testing.T) {
	t.Parallel()
	tags := `{"models":[
	 {"name":"qwen3:8b","size":1,"digest":"aaa","capabilities":["completion","tools","thinking"],
	  "details":{"family":"qwen3","parameter_size":"8B","quantization_level":"Q4_K_M","context_length":40960}},
	 {"name":"llava:7b","size":2,"digest":"bbb","capabilities":["completion","vision"],"details":{"context_length":4096}},
	 {"name":"gpt-oss:120b-cloud","digest":"ccc","remote_host":"https://ollama.com","capabilities":["completion","tools","thinking"],
	  "details":{"context_length":131072}}]}`
	for _, version := range []string{"0.34.1", "0.40.26"} {
		server, shows := hostWithModels(t, version, tags, nil)
		models, err := ListHostModels(context.Background(), addrOf(server), filepath.Join(t.TempDir(), "host.json"))
		if err != nil {
			t.Fatal(err)
		}
		if shows.Load() != 0 {
			t.Errorf("%s: asked %d times about models that the list describes", version, shows.Load())
		}
		want := []HostModel{
			{Name: "qwen3:8b", Digest: "aaa", Size: 1, Family: "qwen3", Parameters: "8B", Quantization: "Q4_K_M", ContextLength: 40960, CapabilitiesKnown: true, Tools: true, Thinking: true},
			{Name: "llava:7b", Digest: "bbb", Size: 2, ContextLength: 4096, CapabilitiesKnown: true, Vision: true},
			{Name: "gpt-oss:120b-cloud", Digest: "ccc", ContextLength: 131072, CapabilitiesKnown: true, Tools: true, Thinking: true, Cloud: true, RemoteHost: "https://ollama.com"},
		}
		if !slices.Equal(models, want) {
			t.Errorf("%s: got\n%+v\nwant\n%+v", version, models, want)
		}
	}
}

// From 0.30 to 0.34.0 the list has capabilities too, and they can be wrong: it does not read the
// chat template in the model's file, and /api/show does.
func TestAnOlderListIsNotTakenForWhatAModelCanDo(t *testing.T) {
	t.Parallel()
	tags := `{"models":[{"name":"m:1b","digest":"aaa","capabilities":["completion"],"details":{"context_length":4096}}]}`
	for _, version := range []string{"0.30.0", "0.33.0", "0.34.0", "0.0.0"} {
		server, shows := hostWithModels(t, version, tags, map[string]string{"m:1b": `{"capabilities":["completion","tools"]}`})
		models, err := ListHostModels(context.Background(), addrOf(server), "")
		if err != nil || len(models) != 1 {
			t.Fatalf("%s: %v %+v", version, err, models)
		}
		if shows.Load() != 1 {
			t.Errorf("%s: asked %d times, want once", version, shows.Load())
		}
		if known := version != "0.0.0"; models[0].Tools != known || models[0].CapabilitiesKnown != known {
			t.Errorf("%s: %+v, want what /api/show says", version, models[0])
		}
	}
}

// A model that Ollama could not read is in the list with nothing said of it.
func TestARowThatSaysTooLittleIsAskedAbout(t *testing.T) {
	t.Parallel()
	tags := `{"models":[
	 {"name":"whole:1b","digest":"aaa","capabilities":["completion"],"details":{"context_length":4096}},
	 {"name":"nothing:1b","digest":"bbb","details":{"context_length":4096}},
	 {"name":"window:1b","digest":"ccc","capabilities":["completion","tools"],"details":{}},
	 {"name":"broken:1b","digest":"ddd","capabilities":["completion","tools"],"details":{}},
	 {"name":"loose:1b"},{"name":"loose:2b"}]}`
	server, shows := hostWithModels(t, "0.40.26", tags, map[string]string{
		"nothing:1b": `{"capabilities":["completion","tools"]}`,
		"window:1b":  `{"capabilities":["completion","tools"],"model_info":{"general.architecture":"x","x.context_length":8192}}`,
		"loose:1b":   `{"capabilities":["tools"],"details":{"context_length":100}}`,
		"loose:2b":   `{"capabilities":["vision"],"details":{"context_length":200}}`,
	})
	cache := filepath.Join(t.TempDir(), "host.json")
	models, err := ListHostModels(context.Background(), addrOf(server), cache)
	if err != nil || len(models) != 6 {
		t.Fatalf("%v %+v", err, models)
	}
	if shows.Load() != 5 {
		t.Errorf("asked %d times, want once for each row that says too little", shows.Load())
	}
	if m := models[1]; !m.CapabilitiesKnown || !m.Tools || m.ContextLength != 4096 {
		t.Errorf("without capabilities in the list: %+v", m)
	}
	if m := models[2]; !m.Tools || m.ContextLength != 8192 {
		t.Errorf("without a window in the list: %+v", m)
	}
	// Nobody answers for the last one, and what the list says of it stands.
	if m := models[3]; !m.CapabilitiesKnown || !m.Tools || m.ContextLength != 0 {
		t.Errorf("with no answer: %+v", m)
	}
	// Two without a digest are not one model.
	if a, b := models[4], models[5]; !a.Tools || a.ContextLength != 100 || !b.Vision || b.Tools || b.ContextLength != 200 {
		t.Errorf("without a digest: %+v and %+v", a, b)
	}
	// An answer is remembered by its digest, and no answer is not remembered.
	shows.Store(0)
	if again, err := ListHostModels(context.Background(), addrOf(server), cache); err != nil || !slices.Equal(again, models) {
		t.Errorf("the second time: %v %+v", err, again)
	}
	if shows.Load() != 3 {
		t.Errorf("asked %d times the second time, want about the one without an answer and the two without a digest", shows.Load())
	}
}

// together is how many questions may wait at the same time. It is not read from the code, which
// could say one.
const together = 4

// slowShows is a server that answers /api/show only when as many questions wait as may wait at
// once. most is the largest number of them that waited together.
func slowShows(t *testing.T, version, tags string, answer func(model string) string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var waiting, most atomic.Int32
	full := make(chan struct{})
	var open sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = fmt.Fprintf(w, `{"version":%q}`, version)
		case "/api/tags":
			_, _ = w.Write([]byte(tags))
		case "/api/show":
			now := waiting.Add(1)
			defer waiting.Add(-1)
			for old := most.Load(); now > old && !most.CompareAndSwap(old, now); old = most.Load() {
			}
			if now == together {
				time.Sleep(50 * time.Millisecond) // for one more, if there is no limit
				open.Do(func() { close(full) })
			}
			select {
			case <-full:
			case <-time.After(300 * time.Millisecond): // they come one after the other
			}
			var req struct{ Model string }
			_ = json.NewDecoder(r.Body).Decode(&req)
			_, _ = w.Write([]byte(answer(req.Model)))
		default:
			_, _ = w.Write([]byte("Ollama is running"))
		}
	}))
	t.Cleanup(server.Close)
	return server, &most
}

func TestModelsAreAskedAboutSideBySide(t *testing.T) {
	t.Parallel()
	var rows, want []string
	for i := range together {
		want = append(want, fmt.Sprintf("m%d:1b %d", i, 1000+i))
		rows = append(rows, fmt.Sprintf(`{"name":"m%d:1b","digest":"d%d"}`, i, i))
	}
	server, most := slowShows(t, "0.33.0", `{"models":[`+strings.Join(rows, ",")+`]}`, func(model string) string {
		return fmt.Sprintf(`{"capabilities":["tools"],"details":{"context_length":100%s}}`, model[1:2])
	})
	models, err := ListHostModels(context.Background(), addrOf(server), "")
	if err != nil {
		t.Fatal(err)
	}
	if most.Load() != together {
		t.Errorf("%d questions waited together, want %d", most.Load(), together)
	}
	var got []string
	for _, m := range models {
		got = append(got, fmt.Sprintf("%s %d", m.Name, m.ContextLength))
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want each with its own answer and in the order of the list: %q", got, want)
	}
}

func TestCloudModelsAreAskedAboutSideBySideAndNotAllAtOnce(t *testing.T) {
	t.Parallel()
	var catalog []CloudCatalogModel
	var want []string
	for i := range together * 2 {
		catalog = append(catalog, CloudCatalogModel{Name: fmt.Sprintf("m%d", i), Digest: fmt.Sprintf("d%d", i)})
		if i != 2 { // the server says that this one is none
			want = append(want, fmt.Sprintf("m%d:cloud %d", i, 1000+i))
		}
	}
	server, most := slowShows(t, "0.40.26", "", func(model string) string {
		if model == "m2:cloud" {
			return `{}`
		}
		return fmt.Sprintf(`{"remote_host":"https://ollama.com","details":{"context_length":100%s}}`, model[1:2])
	})
	models, err := ListCloudModels(context.Background(), addrOf(server), "0.40.26", "", catalog)
	if err != nil {
		t.Fatal(err)
	}
	if most.Load() != together {
		t.Errorf("%d questions waited together, want %d", most.Load(), together)
	}
	var got []string
	for _, m := range models {
		got = append(got, fmt.Sprintf("%s %d", m.Name, m.ContextLength))
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want each with its own answer and in the order of the catalogue: %q", got, want)
	}
}

// On a slow connection the time is over before every question has its answer. Those that have one
// are not asked again, or the list would never be complete.
func TestAnswersFromBeforeTheTimeWasOverAreKept(t *testing.T) {
	t.Parallel()
	var catalog []CloudCatalogModel
	for i := range together + 1 {
		catalog = append(catalog, CloudCatalogModel{Name: fmt.Sprintf("m%d", i), Digest: fmt.Sprintf("d%d", i)})
	}
	last := catalog[together].Name + ":cloud"
	ctx, over := context.WithCancel(context.Background())
	defer over()
	var asked atomic.Int32
	var fast atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		var req struct{ Model string }
		_ = json.NewDecoder(r.Body).Decode(&req)
		if !fast.Load() && req.Model != "m0:cloud" {
			if req.Model == last { // it is asked about only once the first has its answer
				over()
			}
			<-r.Context().Done()
			return
		}
		_, _ = w.Write([]byte(`{"remote_host":"https://ollama.com"}`))
	}))
	defer server.Close()
	cache := filepath.Join(t.TempDir(), "host.json")
	models, err := ListCloudModels(ctx, addrOf(server), "0.40.26", cache, catalog)
	if err == nil || len(models) != 1 {
		t.Fatalf("the first listing = %+v, %v; want the one that was answered, and an error", models, err)
	}
	asked.Store(0)
	fast.Store(true)
	models, err = ListCloudModels(context.Background(), addrOf(server), "0.40.26", cache, catalog)
	if err != nil || len(models) != len(catalog) {
		t.Fatalf("the second listing = %+v, %v", models, err)
	}
	if asked.Load() != together {
		t.Errorf("asked %d times, want only about those that had no answer: %d", asked.Load(), together)
	}
}
