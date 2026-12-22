// Package wordfreq holds the 100 000 most frequent Kyrgyz word forms on the
// web, in order of frequency.
//
// The list was counted on the Kyrgyz part of the MADLAD-400 corpus
// (Kudugunta et al., 2023, https://huggingface.co/datasets/allenai/MADLAD-400,
// ODC-BY): 176 million words after removing repeated lines. It describes
// usage, not correctness: common misspellings are in it too.
package wordfreq

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"strings"
	"sync"
)

//go:embed ky.txt.gz
var packed []byte

var ranks = sync.OnceValue(func() map[string]int32 {
	m := make(map[string]int32, 100_000)
	z, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		panic("wordfreq: " + err.Error()) // the embedded file is broken
	}
	sc := bufio.NewScanner(z)
	for sc.Scan() {
		m[sc.Text()] = int32(len(m) + 1)
	}
	return m
})

// Rank returns the place of the word in the list, from 1, or 0 when the word is
// not there. Letter case does not matter. Words shorter than three letters are
// not listed.
func Rank(word string) int { return int(ranks()[strings.ToLower(word)]) }
