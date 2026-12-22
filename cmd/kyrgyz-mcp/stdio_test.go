package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/Teit-Dev/kyrgyz-mcp/internal/server"
)

type buffer struct{ bytes.Buffer }

func (*buffer) Close() error { return nil }

// A script may write its requests and close the pipe at once.
func TestAnswersBeforeEOF(t *testing.T) {
	in := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"ky_number_to_words","arguments":{"number":"7"}}}`
	var out buffer
	_ = server.New(server.Config{}).Run(t.Context(), stdio(io.NopCloser(strings.NewReader(in)), &out))
	if !strings.Contains(out.String(), "жети") {
		t.Errorf("got %q", out.String())
	}
}
