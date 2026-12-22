package main

import (
	"bytes"
	"encoding/json"
	"io"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// stdio is the transport over stdin and stdout. The end of the input is held
// back until the requests already read are answered: a script may write its
// requests and close the pipe at once.
func stdio(in io.ReadCloser, out io.WriteCloser) mcp.Transport {
	var open atomic.Int64
	return &mcp.IOTransport{Reader: &input{ReadCloser: in, open: &open}, Writer: &output{WriteCloser: out, open: &open}}
}

const lastAnswers = 10 * time.Second

type input struct {
	io.ReadCloser
	open *atomic.Int64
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
		for end := time.Now().Add(lastAnswers); r.open.Load() > 0 && time.Now().Before(end); {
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
	if json.Unmarshal(r.line, &m) == nil && m.Method != "" && len(m.ID) > 0 {
		r.open.Add(1)
	}
	r.line = r.line[:0]
}

type output struct {
	io.WriteCloser
	open *atomic.Int64
}

// Write gets whole messages. An answer has a result or an error and no method.
func (w *output) Write(p []byte) (int, error) {
	n, err := w.WriteCloser.Write(p)
	for _, line := range bytes.Split(p, []byte("\n")) {
		var m struct {
			Method string          `json:"method"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(line, &m) == nil && m.Method == "" && (len(m.Result) > 0 || len(m.Error) > 0) {
			w.open.Add(-1)
		}
	}
	return n, err
}
