package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestIndexRoundtrip(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), "alfa")
	writeFile(t, filepath.Join(root, "sub", "b.txt"), "beta")

	index := NewDestinationIndex(root)
	if err := index.Refresh(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(index.Entries) != 2 {
		t.Fatalf("esperava 2 entradas, veio %d", len(index.Entries))
	}
	for _, meta := range index.Entries {
		if meta.Hash == "" {
			t.Error("entrada sem hash")
		}
	}

	// recarrega do manifesto gravado
	index2 := NewDestinationIndex(root)
	index2.Load()
	if len(index2.Entries) != len(index.Entries) {
		t.Fatalf("recarga divergente: %d != %d", len(index2.Entries), len(index.Entries))
	}

	// arquivo alterado (mesmo nome): o hash é recalculado
	writeFile(t, filepath.Join(root, "a.txt"), "alfa-modificado")
	if err := index2.Refresh(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if index2.Entries["a.txt"].Hash == index.Entries["a.txt"].Hash {
		t.Error("hash deveria ter mudado após alteração do conteúdo")
	}
}

func TestIndexCorruptedManifestRecovers(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), "alfa")
	os.WriteFile(filepath.Join(root, manifestName), []byte("{isso não é json válido"), 0o644)

	index := NewDestinationIndex(root)
	index.Load() // não pode entrar em pânico
	if len(index.Entries) != 0 {
		t.Fatal("manifesto corrompido deveria resultar em índice vazio")
	}
	if err := index.Refresh(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(index.Entries) != 1 {
		t.Fatalf("esperava 1 entrada após recuperação, veio %d", len(index.Entries))
	}
}

func TestIndexIgnoresManifestAndLocalTrash(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), "alfa")
	os.MkdirAll(filepath.Join(root, ".lixeira-organizador"), 0o755)
	writeFile(t, filepath.Join(root, ".lixeira-organizador", "b.txt"), "beta")

	index := NewDestinationIndex(root)
	if err := index.Refresh(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := index.Entries[manifestName]; ok {
		t.Error("manifesto não deveria ser indexado")
	}
	for rel := range index.Entries {
		if rel == ".lixeira-organizador/b.txt" {
			t.Error("lixeira local não deveria ser indexada")
		}
	}
	if len(index.Entries) != 1 {
		t.Fatalf("esperava só a.txt, veio %d entradas", len(index.Entries))
	}
}
