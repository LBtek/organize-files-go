package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/LBtek/organize-files/internal/trash"
)

func TestExecutorReportsFailures(t *testing.T) {
	// pasta que não está vazia não pode ser removida por DeleteEmptyDir
	nonEmpty := filepath.Join(t.TempDir(), "cheia")
	os.MkdirAll(nonEmpty, 0o755)
	writeFile(t, filepath.Join(nonEmpty, "f.txt"), "x")

	plan := &Plan{Operations: []Operation{{Kind: DeleteEmptyDir, Source: nonEmpty}}}
	exec := &Executor{PermanentDelete: true, TrashFn: func(string) error { return nil }}
	report := exec.Run(context.Background(), plan)
	if report.Failed != 1 {
		t.Fatalf("esperava 1 falha, veio %d", report.Failed)
	}
	if _, err := os.Stat(nonEmpty); err != nil {
		t.Fatal("nada deveria ter sido destruído:", err)
	}
}

func TestExecutorTrashFallback(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	os.MkdirAll(src, 0o755)
	f := filepath.Join(src, "x.txt")
	os.WriteFile(f, []byte("x"), 0o644)

	failingTrash := func(string) error { return &trash.Error{Reason: "falha no teste"} }
	exec := &Executor{
		PermanentDelete: false,
		TrashFn:         failingTrash,
		FallbackTrash:   filepath.Join(dir, "dest"),
	}
	if err := exec.remove(f); err != nil {
		t.Fatalf("esperava fallback sem erro, veio: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "dest", trash.LocalTrashName, "x.txt")); err != nil {
		t.Error("arquivo deveria estar na lixeira local:", err)
	}
}

func TestExecutorOrderMovesBeforeDeletes(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	os.MkdirAll(filepath.Join(src, "sub"), 0o755)
	f := filepath.Join(src, "sub", "a.txt")
	os.WriteFile(f, []byte("x"), 0o644)
	dst := filepath.Join(dir, "dst")

	// mesmo plano embaralhado: a remoção da pasta vem ANTES do movimento
	plan := &Plan{Operations: []Operation{
		{Kind: DeleteEmptyDir, Source: filepath.Join(src, "sub")},
		{Kind: Move, Source: f, Destination: filepath.Join(dst, "textos", "txt", "a.txt")},
	}}
	exec := &Executor{PermanentDelete: true, TrashFn: func(string) error { return nil }}
	report := exec.Run(context.Background(), plan)
	if report.Failed != 0 {
		t.Fatalf("esperava sucesso total, veio: %v", report.Failures)
	}
	if _, err := os.Stat(filepath.Join(dst, "textos", "txt", "a.txt")); err != nil {
		t.Fatal("arquivo deveria ter sido movido:", err)
	}
}
