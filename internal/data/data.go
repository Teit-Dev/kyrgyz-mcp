// Package data installs and opens the optional data packages. They are kept
// apart from the program because their licenses differ from its own.
package data

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Teit-Dev/kyrgyz-mcp/dict"
	"github.com/Teit-Dev/kyrgyz-mcp/morph"
)

// Version is the tag of the data branch that this program works with.
const Version = "data-v2"

const baseURL = "https://raw.githubusercontent.com/Teit-Dev/kyrgyz-mcp/" + Version + "/packages/"

const maxSize = 64 << 20

// Package describes a data package.
type Package struct {
	Name    string
	About   string
	Source  string
	License string
	sha256  string
	files   []string // required files
	sizes   []int64  // their sizes, to notice a damaged package
}

// Packages lists the known packages.
var Packages = []Package{
	{
		Name: "morphology", About: "analysis and generation of word forms, spelling",
		Source: "Apertium Kyrgyz, with words added by TEIT DEV", License: "GPL-3.0",
		sha256: "902a492f3109492746262c900d253270c74639b577c947c1fd68e0882a3af9e4",
		files:  []string{"analyser.att.gz", "generator.att.gz"},
		sizes:  []int64{323467, 351212},
	},
	{
		Name: "dictionary", About: "dictionary with Russian and English translations",
		Source: "Wiktionary, extracted by kaikki.org, and the Kyrgyz Wikipedia", License: "CC BY-SA 4.0",
		sha256: "e426dff384b4bd3c664a905acd0e9cea60c01284b0635f99f8d741d2835f95c7",
		files:  []string{"entries.jsonl.gz", "translations.jsonl.gz"},
		sizes:  []int64{123528, 481514},
	},
}

// Find returns the package with the given name.
func Find(name string) (Package, error) {
	var names []string
	for _, p := range Packages {
		if p.Name == name {
			return p, nil
		}
		names = append(names, p.Name)
	}
	return Package{}, fmt.Errorf("unknown package %q: choose from %s", name, strings.Join(names, ", "))
}

// NotInstalledError tells the user how to get a missing package.
type NotInstalledError struct {
	Package string
	Reason  string // what the automatic installation is doing, if it is on
}

func (e NotInstalledError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("the language data %q are not ready: %s", e.Package, e.Reason)
	}
	return fmt.Sprintf("the data package %q is not installed; run: kyrgyz-mcp data install %s", e.Package, e.Package)
}

// Store is a directory with installed packages.
type Store struct {
	Dir string

	mu    sync.Mutex
	morph *morph.Morphology
	dict  *dict.Dictionary

	auto auto
}

// DefaultDir returns KYRGYZ_MCP_DATA or a folder in the user's configuration
// directory.
func DefaultDir() (string, error) {
	if d := os.Getenv("KYRGYZ_MCP_DATA"); d != "" {
		return d, nil
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("no place for the data, set KYRGYZ_MCP_DATA: %w", err)
	}
	return filepath.Join(d, "kyrgyz-mcp"), nil
}

// path includes the checksum, so that a new program version never reads the
// data of an old one.
func (s *Store) path(p Package) string { return filepath.Join(s.Dir, p.Name+"-"+p.sha256[:12]) }

// Installed reports whether the package is complete.
func (s *Store) Installed(p Package) bool {
	if s.Dir == "" {
		return false
	}
	for i, f := range p.files {
		st, err := os.Stat(filepath.Join(s.path(p), f))
		if err != nil || i < len(p.sizes) && st.Size() != p.sizes[i] {
			return false
		}
	}
	return true
}

// Install takes the package from a local folder or zip file, or downloads it
// when from is empty. The checksum is verified in both cases.
func (s *Store) Install(ctx context.Context, p Package, from string) error {
	if s.Dir == "" {
		return errors.New("no folder for the data, set KYRGYZ_MCP_DATA")
	}
	var body []byte
	var err error
	if from == "" {
		body, err = download(ctx, baseURL+p.Name+".zip")
	} else {
		if st, e := os.Stat(from); e == nil && st.IsDir() {
			from = filepath.Join(from, p.Name+".zip")
		}
		body, err = os.ReadFile(from)
	}
	if err != nil {
		return err
	}
	if sum := sha256.Sum256(body); hex.EncodeToString(sum[:]) != p.sha256 {
		return fmt.Errorf("the checksum of %s does not match, nothing was installed", p.Name)
	}
	z, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(s.Dir, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, f := range z.File {
		if f.Name != filepath.Base(f.Name) || !filepath.IsLocal(f.Name) {
			return fmt.Errorf("unexpected file %q in the package", f.Name)
		}
		if err := extract(f, filepath.Join(tmp, f.Name)); err != nil {
			return err
		}
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	s.sweep()
	// The folder name holds the checksum: a complete folder is the same package,
	// perhaps installed by another client at this moment.
	if err := os.Rename(tmp, s.path(p)); err == nil || same(tmp, s.path(p)) {
		return nil
	}
	if err := os.Rename(s.path(p), tmp+"-old"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	defer os.RemoveAll(tmp + "-old")
	if err := os.Rename(tmp, s.path(p)); err != nil && !s.Installed(p) {
		return err
	}
	return nil
}

// same reports whether both folders have the files of a, byte for byte.
func same(a, b string) bool {
	files, err := os.ReadDir(a)
	if err != nil {
		return false
	}
	for _, f := range files {
		x, err1 := os.ReadFile(filepath.Join(a, f.Name()))
		y, err2 := os.ReadFile(filepath.Join(b, f.Name()))
		if err1 != nil || err2 != nil || !bytes.Equal(x, y) {
			return false
		}
	}
	return true
}

// sweep deletes what interrupted installations left behind.
func (s *Store) sweep() {
	old, _ := filepath.Glob(filepath.Join(s.Dir, ".install-*"))
	for _, d := range old {
		if st, err := os.Stat(d); err == nil && time.Since(st.ModTime()) > time.Hour {
			_ = os.RemoveAll(d)
		}
	}
}

func extract(f *zip.File, to string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, io.LimitReader(r, maxSize))
	return errors.Join(err, w.Close())
}

func download(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", url, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, maxSize))
}

// Remove deletes an installed package.
func (s *Store) Remove(p Package) error { return os.RemoveAll(s.path(p)) }

// Morphology opens the morphology package. It is read once; a package that is
// installed while the program runs is found on the next call.
func (s *Store) Morphology() (*morph.Morphology, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.morph != nil {
		return s.morph, nil
	}
	p, err := s.ready("morphology")
	if err != nil {
		return nil, err
	}
	var t [2]*morph.Transducer
	for i, f := range p.files {
		err := s.open(p, f, func(r io.Reader) (err error) {
			t[i], err = morph.ReadTransducer(r)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	s.morph = morph.New(t[0], t[1])
	return s.morph, nil
}

// Dictionary opens the dictionary package.
func (s *Store) Dictionary() (*dict.Dictionary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dict != nil {
		return s.dict, nil
	}
	p, err := s.ready("dictionary")
	if err != nil {
		return nil, err
	}
	err = s.open(p, p.files[0], func(entries io.Reader) error {
		return s.open(p, p.files[1], func(translations io.Reader) (err error) {
			s.dict, err = dict.Read(entries, translations)
			return err
		})
	})
	return s.dict, err
}

func (s *Store) ready(name string) (Package, error) {
	p, err := Find(name)
	if err == nil && !s.Installed(p) {
		err = NotInstalledError{name, s.auto.state()}
	}
	return p, err
}

func (s *Store) open(p Package, file string, read func(io.Reader) error) (err error) {
	defer func() {
		if err != nil {
			if s.auto.repair(func() error { return s.Remove(p) }) {
				err = NotInstalledError{p.Name, "the files were damaged and are being downloaded again, try again in a minute"}
				return
			}
			err = fmt.Errorf("the data package is damaged, run: kyrgyz-mcp data remove %s, then: kyrgyz-mcp data install %s: %w", p.Name, p.Name, err)
		}
	}()
	f, err := os.Open(filepath.Join(s.path(p), file))
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if err := read(z); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	return nil
}
