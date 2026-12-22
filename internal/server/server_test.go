package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connect(t *testing.T, transport mcp.Transport) *mcp.ClientSession {
	t.Helper()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func inMemory(t *testing.T, c Config) *mcp.ClientSession {
	t.Helper()
	ct, st := mcp.NewInMemoryTransports()
	if _, err := New(c).Connect(t.Context(), st, nil); err != nil {
		t.Fatal(err)
	}
	return connect(t, ct)
}

func call(t *testing.T, cs *mcp.ClientSession, tool string, args map[string]any) (map[string]any, *mcp.CallToolResult) {
	t.Helper()
	r, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("%s %v: %v", tool, args, err)
	}
	out, _ := r.StructuredContent.(map[string]any)
	return out, r
}

type args = map[string]any

func TestTools(t *testing.T) {
	cs := inMemory(t, Config{})
	list, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) != 9 {
		t.Errorf("got %d tools, want 9", len(list.Tools))
	}
	for _, tool := range list.Tools {
		if tool.OutputSchema == nil || tool.Description == "" || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s: incomplete definition", tool.Name)
		}
	}
	for _, c := range []struct {
		tool, key, want string
		in              args
	}{
		{"ky_transliterate", "text", "Ysyk-Köl", args{"text": "Ысык-Көл"}},
		{"ky_transliterate", "scheme", "bgn_pcgn", args{"text": "Ысык-Көл"}},
		{"ky_transliterate", "text", "Isık-Köl", args{"text": "Ысык-Көл", "scheme": "common_turkic"}},
		{"ky_transliterate", "text", "Aigul", args{"text": "Айгүл", "scheme": "passport"}},
		{"ky_transliterate", "confidence", "medium", args{"text": "jangy", "direction": "to_cyrillic"}},
		{"ky_normalize", "text", "Талас", args{"text": "Taлаc"}},
		{"ky_number_to_words", "text", "бир миң беш жүз", args{"number": "1500"}},
		{"ky_number_to_words", "text", "миң беш жүз", args{"number": "1500", "omit_one": true}},
		{"ky_number_to_words", "text", "бир миң беш жүз сом элүү тыйын", args{"number": "1500.50", "kind": "money"}},
		{"ky_number_to_words", "text", "жыйырма биринчи", args{"number": "21", "kind": "ordinal"}},
		{"ky_date_to_words", "text", "2027-жылдын 21-марты", args{"date": "2027-03-21"}},
		{"ky_date_to_words", "text", "2027-жылдын 21-мартында, саат 14:30", args{"date": "2027-03-21", "time": "14:30", "case": "locative"}},
		{"ky_date_to_words", "text", "саат тогуздан беш мүнөт өттү", args{"time": "09:05", "style": "words", "spoken": true}},
		{"ky_number_to_words", "text", "бир миң беш жүз", args{"number": 1500}},
		{"ky_number_to_words", "text", "бир бүтүн жүздөн жыйырма беш", args{"number": 1.25}},
		{"ky_number_to_words", "text", "бир миң беш жүз сом", args{"number": "1 500 сом", "kind": "money"}},
		{"ky_transliterate", "text", "Чуй", args{"text": "Chuy", "direction": "to_cyrillic", "scheme": "common_turkic"}},
		{"ky_transliterate", "confidence", "low", args{"text": "Chuy", "direction": "to_cyrillic", "scheme": "common_turkic"}},
		{"ky_date_to_words", "text", "2027-жылдын 21-марты", args{"date": "21.03.2027"}},
		{"ky_detect_language", "language", "ky", args{"text": "Бүгүн аба ырайы жакшы болот"}},
		{"ky_detect_language", "language", "und", args{"text": ""}},
	} {
		out, r := call(t, cs, c.tool, c.in)
		if r.IsError || out[c.key] != c.want {
			t.Errorf("%s %v: got %v, want %s=%q", c.tool, c.in, out, c.key, c.want)
		}
		if src, _ := out["source"].(map[string]any); src["license"] == nil {
			t.Errorf("%s: no source license", c.tool)
		}
	}
}

func TestToolErrors(t *testing.T) {
	cs := inMemory(t, Config{MaxChars: 10})
	for _, c := range []struct {
		tool string
		in   args
	}{
		{"ky_normalize", args{"text": "он бир ашык тамга"}},
		{"ky_transliterate", args{"text": "а", "scheme": "nope"}},
		{"ky_transliterate", args{"text": "a", "scheme": "passport", "direction": "to_cyrillic"}},
		{"ky_number_to_words", args{"number": "abc"}},
		{"ky_number_to_words", args{"number": "1.5", "kind": "ordinal"}},
		{"ky_number_to_words", args{"number": "1,500", "kind": "money"}}, // one and a half, or fifteen hundred
		{"ky_number_to_words", args{"number": "1.500"}},
		{"ky_date_to_words", args{}},
		{"ky_date_to_words", args{"time": "09:05", "spoken": true}},
		{"ky_date_to_words", args{"date": "2027-02-30"}},
		{"ky_date_to_words", args{"time": "10:00", "case": "dative"}},
	} {
		if out, r := call(t, cs, c.tool, c.in); !r.IsError {
			t.Errorf("%s %v: want a tool error, got %v", c.tool, c.in, out)
		}
	}
}

// A page of one letter has thousands of ambiguities; the answer must stay short.
func TestAmbiguitiesAreLimited(t *testing.T) {
	out, _ := call(t, inMemory(t, Config{}), "ky_transliterate", args{"text": strings.Repeat("y", 5000), "direction": "to_cyrillic"})
	if list, _ := out["ambiguities"].([]any); len(list) != maxAmbiguities || fmt.Sprint(out["more_ambiguities"]) != "4900" {
		t.Errorf("got %d ambiguities, more: %v", len(list), out["more_ambiguities"])
	}
}

func TestResources(t *testing.T) {
	cs := inMemory(t, Config{})
	list, err := cs.ListResources(t.Context(), nil)
	if err != nil || len(list.Resources) != 3 {
		t.Fatalf("got %+v, %v", list, err)
	}
	for _, r := range list.Resources {
		got, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: r.URI})
		if err != nil || !json.Valid([]byte(got.Contents[0].Text)) {
			t.Errorf("%s: %v", r.URI, err)
		}
	}
}

func TestLogsHoldNoText(t *testing.T) {
	var buf bytes.Buffer
	cs := inMemory(t, Config{Logger: slog.New(slog.NewTextHandler(&buf, nil))})
	call(t, cs, "ky_normalize", args{"text": "купуясыр"})
	call(t, cs, "ky_number_to_words", args{"number": "купуясыр"})
	if s := buf.String(); !strings.Contains(s, "chars=8") || strings.Contains(s, "купуясыр") {
		t.Errorf("log: %s", s)
	}
}

func TestHTTP(t *testing.T) {
	ts := httptest.NewServer(Handler(New(Config{}), HTTPConfig{Token: "secret", PerMinute: 20}))
	defer ts.Close()
	status := func(path string) int {
		r, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = r.Body.Close()
		return r.StatusCode
	}
	if got := status("/healthz"); got != http.StatusOK {
		t.Errorf("healthz: %d", got)
	}
	if got := status("/mcp"); got != http.StatusUnauthorized {
		t.Errorf("no token: %d", got)
	}
	cs := connect(t, &mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer("secret")}})
	if out, _ := call(t, cs, "ky_number_to_words", args{"number": "7"}); out["text"] != "жети" {
		t.Errorf("got %v", out)
	}
	limited := false
	for range 25 {
		limited = limited || status("/mcp") == http.StatusTooManyRequests
	}
	if !limited || status("/healthz") != http.StatusOK {
		t.Error("the rate limit must apply to /mcp and not to /healthz")
	}
}

func post(h http.Handler, addr, token, body string) int {
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.RemoteAddr = addr
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		r.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

const ping = `{"jsonrpc":"2.0","id":1,"method":"ping"}`

func TestLimits(t *testing.T) {
	h := Handler(New(Config{}), HTTPConfig{Token: "secret\n", PerMinute: 2})
	for range 5 {
		post(h, "192.0.2.1:1", "", ping)
	}
	if got := post(h, "192.0.2.1:1", "bearer secret", ping); got != http.StatusOK {
		t.Errorf("strangers behind the same proxy lock a user out: %d", got)
	}
	if got := post(h, "192.0.2.2:1", "Bearer secret", " ["+ping+","+ping+"]"); got != http.StatusBadRequest {
		t.Errorf("batch: %d", got)
	}
	post(h, "[2001:db8::1]:1", "Bearer secret", ping)
	post(h, "[2001:db8::2]:1", "Bearer secret", ping)
	if got := post(h, "[2001:db8::3]:1", "Bearer secret", ping); got != http.StatusTooManyRequests {
		t.Errorf("one IPv6 network has many limits: %d", got)
	}
}

// A proxy on the same machine passes the public name on.
func TestBehindProxy(t *testing.T) {
	for token, want := range map[string]int{"secret": http.StatusOK, "": http.StatusForbidden} {
		ts := httptest.NewServer(Handler(New(Config{}), HTTPConfig{Token: token}))
		r, err := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(ping))
		if err != nil {
			t.Fatal(err)
		}
		r.Host = "mcp.example.com"
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("token %q: got %d, want %d", token, res.StatusCode, want)
		}
		ts.Close()
	}
}

// Clients that send nothing after the headers must not take the slots.
func TestSlowClients(t *testing.T) {
	ts := httptest.NewServer(Handler(New(Config{}), HTTPConfig{PerMinute: 1000}))
	defer ts.Close()
	for range 100 {
		c, err := net.Dial("tcp", ts.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		fmt.Fprint(c, "POST /mcp HTTP/1.1\r\nHost: 127.0.0.1\r\nContent-Type: application/json\r\nContent-Length: 1000\r\n\r\n{")
	}
	cs := connect(t, &mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp"})
	start := time.Now()
	if out, _ := call(t, cs, "ky_number_to_words", args{"number": "7"}); out["text"] != "жети" || time.Since(start) > 3*time.Second {
		t.Errorf("got %v after %v", out, time.Since(start))
	}
}

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}
