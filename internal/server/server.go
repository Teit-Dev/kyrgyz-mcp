// Package server exposes the language packages as an MCP server.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"time"
	"unicode/utf8"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Teit-Dev/kyrgyz-mcp/internal/data"
)

// DefaultMaxChars is the default limit for the length of an input text.
const DefaultMaxChars = 20_000

// Config configures the server.
type Config struct {
	Version  string
	MaxChars int          // DefaultMaxChars if zero
	Logger   *slog.Logger // discards if nil
	Data     *data.Store  // optional data packages; none if nil
}

const instructions = `Tools for the Kyrgyz language (кыргыз тили). Use them instead of guessing: ` +
	`transliteration, text clean-up, numbers, money and dates in words, language detection, word analysis, declension and conjugation, spelling, dictionary. ` +
	`Kyrgyz is officially written in Cyrillic; every Latin scheme here is unofficial.`

// Source tells where a result comes from.
type Source struct {
	Name    string `json:"name"`
	License string `json:"license"`
}

func own(name string) Source { return Source{"kyrgyz-mcp: " + name, "Apache-2.0"} }

// New builds the MCP server with all tools and resources.
func New(c Config) *mcp.Server {
	if c.MaxChars <= 0 {
		c.MaxChars = DefaultMaxChars
	}
	if c.Logger == nil {
		c.Logger = slog.New(slog.DiscardHandler)
	}
	s := mcp.NewServer(&mcp.Implementation{
		Name: "kyrgyz-mcp", Title: "Kyrgyz MCP", Version: c.Version,
		WebsiteURL: "https://github.com/Teit-Dev/kyrgyz-mcp",
	}, &mcp.ServerOptions{Instructions: instructions})
	if c.Data == nil {
		c.Data = &data.Store{}
	}
	addTools(s, c)
	addLanguageTools(s, c)
	addPrompts(s)
	addResources(s)
	return s
}

// enums maps an input field to its allowed values.
type enums map[string][]any

// add registers a read-only tool. text returns the input that the length limit
// applies to. Logs hold its length and the time taken, never the text itself.
func add[In, Out any](s *mcp.Server, c Config, name, title, description string, e enums,
	text func(In) string, run func(In) (Out, error)) {
	schema, err := jsonschema.For[In](&jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[numberText](): {Types: []string{"string", "number"}},
	}})
	if err != nil {
		panic(fmt.Sprintf("%s: input schema: %v", name, err))
	}
	for field, values := range e {
		p := schema.Properties[field]
		if p == nil {
			panic(fmt.Sprintf("%s: no input field %q", name, field))
		}
		p.Enum = values
	}
	closed := false
	mcp.AddTool(s, &mcp.Tool{
		Name: name, Title: title, Description: description, InputSchema: schema,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &closed},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		start := time.Now()
		n := utf8.RuneCountInString(text(in))
		var out Out
		var err error
		if n > c.MaxChars {
			err = fmt.Errorf("the input has %d characters, the limit is %d: split it into parts", n, c.MaxChars)
		} else {
			out, err = run(in)
		}
		c.Logger.Info("tool", "name", name, "chars", n, "ok", err == nil, "took", time.Since(start))
		return nil, out, err
	})
}
