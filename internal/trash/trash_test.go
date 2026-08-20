package trash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrashMovesToXDG(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")

	f := filepath.Join(t.TempDir(), "arquivo.txt")
	os.WriteFile(f, []byte("conteudo"), 0o644)

	if err := Trash(f); err != nil {
		t.Fatal(err)
	}

	filesDir := filepath.Join(home, ".local", "share", "Trash", "files")
	infoDir := filepath.Join(home, ".local", "share", "Trash", "info")
	if _, err := os.Stat(filepath.Join(filesDir, "arquivo.txt")); err != nil {
		t.Error("arquivo não está na lixeira:", err)
	}
	meta, err := os.ReadFile(filepath.Join(infoDir, "arquivo.txt.trashinfo"))
	if err != nil {
		t.Error("metadata não criado:", err)
	}
	if !strings.Contains(string(meta), "Path=") {
		t.Error("metadata sem o caminho original")
	}
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Error("original deveria ter saído do lugar")
	}
}

func TestTrashNameCollision(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")

	dirA := filepath.Join(t.TempDir(), "a")
	dirB := filepath.Join(t.TempDir(), "b")
	os.MkdirAll(dirA, 0o755)
	os.MkdirAll(dirB, 0o755)
	os.WriteFile(filepath.Join(dirA, "x.txt"), []byte("primeiro"), 0o644)
	os.WriteFile(filepath.Join(dirB, "x.txt"), []byte("segundo"), 0o644)

	if err := Trash(filepath.Join(dirA, "x.txt")); err != nil {
		t.Fatal(err)
	}
	if err := Trash(filepath.Join(dirB, "x.txt")); err != nil {
		t.Fatal(err)
	}

	filesDir := filepath.Join(home, ".local", "share", "Trash", "files")
	for _, name := range []string{"x.txt", "x (2).txt"} {
		if _, err := os.Stat(filepath.Join(filesDir, name)); err != nil {
			t.Errorf("esperava %s na lixeira: %v", name, err)
		}
	}
}

func TestTrashMissingIsIdempotent(t *testing.T) {
	if err := Trash(filepath.Join(t.TempDir(), "nao-existe")); err != nil {
		t.Fatal("item inexistente não deveria gerar erro:", err)
	}
}

func TestMoveToLocalTrash(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "destino")
	os.MkdirAll(root, 0o755)
	f := filepath.Join(dir, "x.txt")
	os.WriteFile(f, []byte("conteudo"), 0o644)

	target, err := MoveToLocalTrash(f, root)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(target) != "x.txt" {
		t.Errorf("esperava x.txt na lixeira local, veio %s", filepath.Base(target))
	}
	if _, err := os.Stat(filepath.Join(root, LocalTrashName, "x.txt")); err != nil {
		t.Error("item não está na lixeira local:", err)
	}
}
