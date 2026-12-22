package main

import (
	"bytes"
	"encoding/json"
	"io"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// stdio is the transport over stdin and stdout. The end of the input is held
// back until the requests already read are answered: a script may write its
// requests and close the pipe at once.
func stdio(in io.ReadCloser, out io.WriteCloser) mcp.Transport {
	open := &requests{ids: map[string]bool{}}
	return &mcp.IOTransport{Reader: &input{ReadCloser: in, open: open}, Writer: &output{WriteCloser: out, open: open}}
}

// requests are the ids of the requests without an answer.
type requests struct {
	mu  sync.Mutex
	ids map[string]bool
}

func (r *requests) set(id json.RawMessage, open bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if open && len(id) > 0 && string(id) != "null" {
		r.ids[string(id)] = true
	} else {
		delete(r.ids, string(id))
	}
}

func (r *requests) none() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.ids) == 0
}

const lastAnswers = 10 * time.Second

type input struct {
	io.ReadCloser
	open *requests
	line []byte
}

func (r *input) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	for _, b := range p[:n] {
		if b != '\n' {
			r.line = append(r.line, b)
			continue
		}
		r.count()
	}
	if err == io.EOF {
		if n > 0 {
			return n, nil // the end comes with the next call
		}
		r.count()
		for end := time.Now().Add(lastAnswers); !r.open.none() && time.Now().Before(end); {
			time.Sleep(5 * time.Millisecond)
		}
	}
	return n, err
}

// count notes a request, which has both a method and an id.
func (r *input) count() {
	var m struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
	}
	if json.Unmarshal(r.line, &m) == nil && m.Method != "" {
		r.open.set(m.ID, true)
	}
	r.line = r.line[:0]
}

type output struct {
	io.WriteCloser
	open *requests
}

// Write gets whole messages. An answer has a result or an error and no method.
func (w *output) Write(p []byte) (int, error) {
	n, err := w.WriteCloser.Write(p)
	for _, line := range bytes.Split(p, []byte("\n")) {
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(line, &m) == nil && m.Method == "" && (len(m.Result) > 0 || len(m.Error) > 0) {
			w.open.set(m.ID, false)
		}
	}
	return n, err
}
