package server

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Teit-Dev/kyrgyz-mcp/translit"
)

type grammarCase struct {
	Case     string   `json:"case"`
	Kyrgyz   string   `json:"kyrgyz"`
	Question string   `json:"question"`
	Endings  []string `json:"endings"`
	Example  string   `json:"example"`
}

var cases = []grammarCase{
	{"nominative", "атооч", "ким? эмне?", []string{}, "китеп"},
	{"genitive", "илик", "кимдин? эмненин?", []string{"нын", "нин", "нун", "нүн", "дын", "дин", "дун", "дүн", "тын", "тин", "тун", "түн"}, "китептин"},
	{"dative", "барыш", "кимге? эмнеге?", []string{"га", "ге", "го", "гө", "ка", "ке", "ко", "кө"}, "китепке"},
	{"accusative", "табыш", "кимди? эмнени?", []string{"ны", "ни", "ну", "нү", "ды", "ди", "ду", "дү", "ты", "ти", "ту", "тү"}, "китепти"},
	{"locative", "жатыш", "кимде? эмнеде? кайда?", []string{"да", "де", "до", "дө", "та", "те", "то", "тө"}, "китепте"},
	{"ablative", "чыгыш", "кимден? эмнеден? кайдан?", []string{"дан", "ден", "дон", "дөн", "тан", "тен", "тон", "төн"}, "китептен"},
}

func addResources(s *mcp.Server) {
	type schemeTable struct {
		translit.Info
		Table []translit.Pair `json:"table"`
	}
	var schemes []schemeTable
	for _, i := range translit.Schemes() {
		schemes = append(schemes, schemeTable{i, translit.Table(i.Scheme)})
	}
	var letters []string
	for _, r := range translit.Alphabet {
		letters = append(letters, string(r))
	}

	addJSON(s, "kyrgyz://alphabet", "alphabet", "Kyrgyz alphabet", "The 36 letters in order.",
		map[string]any{"script": "Cyrillic", "official": true, "letters": letters})
	addJSON(s, "kyrgyz://transliteration", "transliteration", "Transliteration schemes",
		"Letter tables of the Latin schemes, their purpose and status. None of them is official.",
		map[string]any{"official_latin": false, "schemes": schemes})
	addJSON(s, "kyrgyz://cases", "cases", "Kyrgyz cases",
		"The six grammatical cases with their questions, endings and examples.",
		map[string]any{"cases": cases})
}

func addJSON(s *mcp.Server, uri, name, title, description string, v any) {
	const mime = "application/json"
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	s.AddResource(&mcp.Resource{URI: uri, Name: name, Title: title, Description: description, MIMEType: mime},
		func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: mime, Text: string(b)}}}, nil
		})
}
