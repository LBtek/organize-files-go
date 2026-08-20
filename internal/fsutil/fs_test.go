package fsutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsWithin(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "a")
	child := filepath.Join(root, "b", "c")
	if !IsWithin(child, root) {
		t.Error("esperava true para filho")
	}
	if !IsWithin(root, root) {
		t.Error("esperava true para caminho igual")
	}
	if IsWithin(base, root) {
		t.Error("esperava false para pai")
	}
	if IsWithin(filepath.Join(base, "outra"), root) {
		t.Error("esperava false para caminho vizinho")
	}
}

func TestMoveFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "s")
	dst := filepath.Join(dir, "d")
	os.MkdirAll(src, 0o755)
	os.MkdirAll(dst, 0o755)
	f := filepath.Join(src, "x.txt")
	os.WriteFile(f, []byte("oi"), 0o644)

	if err := MoveFile(f, filepath.Join(dst, "x.txt")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "x.txt"))
	if err != nil || string(data) != "oi" {
		t.Fatalf("move falhou: %v", err)
	}
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Error("origem deveria ter sumido")
	}
}

func TestMoveFileCreatesTargetDirs(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "s")
	os.MkdirAll(src, 0o755)
	f := filepath.Join(src, "x.txt")
	os.WriteFile(f, []byte("oi"), 0o644)

	target := filepath.Join(dir, "a", "b", "x.txt")
	if err := MoveFile(f, target); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatal("target não foi criado:", err)
	}
}

func TestMoveDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "pasta")
	os.MkdirAll(filepath.Join(src, "sub"), 0o755)
	os.WriteFile(filepath.Join(src, "sub", "f.txt"), []byte("ok"), 0o644)

	if err := MoveDir(src, filepath.Join(dir, "destino", "pasta")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "destino", "pasta", "sub", "f.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Error("origem deveria ter sumido")
	}
}

func TestUniqueDestination(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "x.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(dir, "x (2).txt"), []byte("b"), 0o644)
	reserved := map[string]struct{}{filepath.Join(dir, "y.txt"): {}}

	// em disco existem x.txt e x (2).txt → próximo livre é x (3).txt
	if got := UniqueDestination(filepath.Join(dir, "x.txt"), reserved); filepath.Base(got) != "x (3).txt" {
		t.Errorf("esperava x (3).txt, veio %s", got)
	}
	// y.txt não existe em disco, mas está reservado → y (2).txt
	if got := UniqueDestination(filepath.Join(dir, "y.txt"), reserved); filepath.Base(got) != "y (2).txt" {
		t.Errorf("esperava y (2).txt, veio %s", got)
	}
}
