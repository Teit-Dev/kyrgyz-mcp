//go:build js && wasm

// Command wasm runs the tools of the demo on the site in the browser, so the
// texts of visitors never leave their computers.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"strings"
	"syscall/js"

	"github.com/Teit-Dev/kyrgyz-mcp/morph"
	"github.com/Teit-Dev/kyrgyz-mcp/numwords"
	"github.com/Teit-Dev/kyrgyz-mcp/spell"
	"github.com/Teit-Dev/kyrgyz-mcp/translit"
	"github.com/Teit-Dev/kyrgyz-mcp/wordfreq"
)

var checker spell.Checker

// load takes the gzipped analyser and returns an error text or "".
func load(_ js.Value, args []js.Value) any {
	b := make([]byte, args[0].Length())
	js.CopyBytesToGo(b, args[0])
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return err.Error()
	}
	t, err := morph.ReadTransducer(z)
	if err != nil {
		return err.Error()
	}
	checker = spell.Checker{Known: morph.New(t, nil).Known, Rank: wordfreq.Rank}
	return ""
}

func check(_ js.Value, args []js.Value) any {
	issues, words := checker.Check(args[0].String(), 3)
	b, _ := json.Marshal(map[string]any{"issues": issues, "words": words})
	return string(b)
}

// number spells a sum of money in som and tyiyn.
func number(_ js.Value, args []js.Value) any {
	d, err := numwords.ParseDecimal(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(args[0].String()), "сом")))
	if err != nil {
		return ""
	}
	s, err := d.Money(numwords.Options{})
	if err != nil {
		return ""
	}
	return s
}

func latin(_ js.Value, args []js.Value) any {
	return translit.ToLatin(args[0].String(), translit.BGN)
}

func main() {
	js.Global().Set("kyrgyz", js.ValueOf(map[string]any{
		"load": js.FuncOf(load), "check": js.FuncOf(check), "number": js.FuncOf(number), "latin": js.FuncOf(latin),
	}))
	select {}
}
