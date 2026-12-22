package data

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func pack(t *testing.T, names ...string) (Package, string) {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range names {
		w, err := z.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("x"))
	}
	_ = z.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "demo.zip"), b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b.Bytes())
	return Package{Name: "demo", sha256: hex.EncodeToString(sum[:]), files: []string{"a.gz"}}, dir
}

func TestInstall(t *testing.T) {
	p, from := pack(t, "a.gz", "README.md")
	s := &Store{Dir: filepath.Join(t.TempDir(), "new")}
	if s.Installed(p) {
		t.Fatal("installed before the installation")
	}
	for range 2 { // the second time replaces the first
		if err := s.Install(t.Context(), p, from); err != nil {
			t.Fatal(err)
		}
	}
	if !s.Installed(p) {
		t.Error("not installed")
	}
	if err := s.Remove(p); err != nil || s.Installed(p) {
		t.Errorf("remove: %v", err)
	}
}

func TestInstallRefuses(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	p, from := pack(t, "a.gz")
	p.sha256 = "00" + p.sha256[2:]
	if err := s.Install(t.Context(), p, from); err == nil {
		t.Error("want an error for a wrong checksum")
	}
	for _, name := range []string{"../a.gz", "x/a.gz"} {
		p, from := pack(t, name)
		if err := s.Install(t.Context(), p, from); err == nil {
			t.Errorf("want an error for the path %q", name)
		}
	}
	if left, _ := os.ReadDir(s.Dir); len(left) != 0 {
		t.Errorf("files left behind: %v", left)
	}
}

func TestMissing(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	var missing NotInstalledError
	if _, err := s.Morphology(); !errors.As(err, &missing) || missing.Package != "morphology" {
		t.Errorf("got %v", err)
	}
	if _, err := s.Dictionary(); !errors.As(err, &missing) {
		t.Errorf("got %v", err)
	}
	if _, err := Find("nope"); err == nil {
		t.Error("want an error for an unknown package")
	}
}
