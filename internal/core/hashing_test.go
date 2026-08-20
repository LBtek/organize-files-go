package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestHashFileDeterministic(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.bin")
	os.WriteFile(p, []byte("conteudo"), 0o644)
	h1, err := hashFile(p)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := hashFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 {
		t.Error("hash deveria ser determinístico")
	}
}

func TestHashFileDiffers(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.bin")
	os.WriteFile(a, []byte("aaaa"), 0o644)
	b := filepath.Join(dir, "b.bin")
	os.WriteFile(b, []byte("bbbb"), 0o644)
	ha, _ := hashFile(a)
	hb, _ := hashFile(b)
	if ha == hb {
		t.Error("conteúdos diferentes com o mesmo hash")
	}
}

func TestHashFilesParallel(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for i := 0; i < 10; i++ {
		p := filepath.Join(dir, fmt.Sprintf("f%d.bin", i))
		os.WriteFile(p, []byte(fmt.Sprintf("conteudo-%d", i)), 0o644)
		paths = append(paths, p)
	}
	results := hashFiles(context.Background(), paths, 0, nil)
	if len(results) != len(paths) {
		t.Fatalf("esperava %d hashes, vieram %d", len(paths), len(results))
	}
}

func TestHashFilesMissingIgnored(t *testing.T) {
	results := hashFiles(context.Background(),
		[]string{filepath.Join(t.TempDir(), "nao-existe")}, 0, nil)
	if len(results) != 0 {
		t.Error("arquivo inexistente não deveria gerar hash")
	}
}
