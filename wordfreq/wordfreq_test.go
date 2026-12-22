package wordfreq

import "testing"

func TestRank(t *testing.T) {
	if len(ranks()) != 100_000 {
		t.Errorf("%d words", len(ranks()))
	}
	if r := Rank("Кыргыз"); r < 1 || r > 200 {
		t.Errorf("кыргыз: rank %d", r)
	}
	if Rank("аскжд") != 0 {
		t.Error("a non-word has a rank")
	}
}
