package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// planFor varre `source` e monta o plano com o destino `dest` (que pode
// conter arquivos para testar a deduplicação contra o destino).
func planFor(t *testing.T, source, dest string, opts OrganizeOptions) Plan {
	t.Helper()
	ctx := context.Background()
	scan, err := scanTree(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	index := NewDestinationIndex(dest)
	index.Refresh(ctx, nil)
	plan, err := buildPlan(ctx, source, dest, scan.Files, scan.Dirs, index, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func movesOf(plan Plan) []Operation {
	var moves []Operation
	for _, op := range plan.Operations {
		if op.Kind == Move {
			moves = append(moves, op)
		}
	}
	return moves
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMoveToCategorySubfolder(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	dest := filepath.Join(t.TempDir(), "dst")
	os.MkdirAll(src, 0o755)
	writeFile(t, filepath.Join(src, "foto.jpg"), "img")
	plan := planFor(t, src, dest, DefaultOptions())
	moves := movesOf(plan)
	if len(moves) != 1 || moves[0].Destination != filepath.Join(dest, "imagens", "jpg", "foto.jpg") {
		t.Fatalf("destino inesperado: %+v", moves)
	}
}

func TestNoExtensionSubfolders(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	dest := filepath.Join(t.TempDir(), "dst")
	os.MkdirAll(src, 0o755)
	writeFile(t, filepath.Join(src, "foto.jpg"), "img")
	opts := DefaultOptions()
	opts.ExtensionSubfolders = false
	plan := planFor(t, src, dest, opts)
	moves := movesOf(plan)
	if len(moves) != 1 || moves[0].Destination != filepath.Join(dest, "imagens", "foto.jpg") {
		t.Fatalf("destino inesperado: %+v", moves)
	}
}

func TestUnknownToOthers(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	dest := filepath.Join(t.TempDir(), "dst")
	os.MkdirAll(src, 0o755)
	writeFile(t, filepath.Join(src, "dado.xyzzy"), "x")
	plan := planFor(t, src, dest, DefaultOptions())
	moves := movesOf(plan)
	if len(moves) != 1 || moves[0].Destination != filepath.Join(dest, "Outros", "dado.xyzzy") {
		t.Fatalf("destino inesperado: %+v", moves)
	}
}

func TestUnknownKept(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(src, 0o755)
	writeFile(t, filepath.Join(src, "dado.xyzzy"), "x")
	opts := DefaultOptions()
	opts.MoveUnknownToOthers = false
	plan := planFor(t, src, filepath.Join(t.TempDir(), "dst"), opts)
	if len(plan.Operations) != 0 {
		t.Fatalf("não deveria haver operações: %+v", plan.Operations)
	}
}

func TestInternalDuplicateKeepsOldest(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(src, 0o755)
	a := filepath.Join(src, "a.txt")
	b := filepath.Join(src, "b.txt")
	writeFile(t, a, "mesmo")
	writeFile(t, b, "mesmo")
	os.Chtimes(a, time.Unix(1000, 0), time.Unix(1000, 0))
	os.Chtimes(b, time.Unix(2000, 0), time.Unix(2000, 0))

	plan := planFor(t, src, filepath.Join(t.TempDir(), "dst"), DefaultOptions())
	var dups []Operation
	for _, op := range plan.Operations {
		if op.Kind == TrashDuplicate {
			dups = append(dups, op)
		}
	}
	if len(dups) != 1 || dups[0].Source != b {
		t.Fatalf("esperava b como duplicado (mais novo): %+v", dups)
	}
	moves := movesOf(plan)
	if len(moves) != 1 || moves[0].Source != a {
		t.Fatalf("esperava a movido (mais antigo): %+v", moves)
	}
}

func TestDuplicateAgainstDestination(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	dest := filepath.Join(t.TempDir(), "dst")
	os.MkdirAll(src, 0o755)
	os.MkdirAll(dest, 0o755)
	writeFile(t, filepath.Join(dest, "foto.jpg"), "X")
	writeFile(t, filepath.Join(src, "outra.jpg"), "X")
	plan := planFor(t, src, dest, DefaultOptions())
	if len(movesOf(plan)) != 0 {
		t.Fatal("não deveria haver movimentos")
	}
	found := false
	for _, op := range plan.Operations {
		if op.Kind == TrashDuplicate {
			found = true
		}
	}
	if !found {
		t.Fatal("esperava operação de duplicado contra o destino")
	}
}

func TestSameNameOnlyAllowsMove(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	dest := filepath.Join(t.TempDir(), "dst")
	os.MkdirAll(src, 0o755)
	os.MkdirAll(dest, 0o755)
	writeFile(t, filepath.Join(dest, "foto.jpg"), "X")
	writeFile(t, filepath.Join(src, "outra.jpg"), "X")
	opts := DefaultOptions()
	opts.SameNameOnly = true
	plan := planFor(t, src, dest, opts)
	moves := movesOf(plan)
	if len(moves) != 1 || moves[0].Destination != filepath.Join(dest, "imagens", "jpg", "outra.jpg") {
		t.Fatalf("esperava movimento com nome diferente: %+v", moves)
	}
}

func TestCollisionWithDifferentContentRenames(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	dest := filepath.Join(t.TempDir(), "dst")
	os.MkdirAll(src, 0o755)
	os.MkdirAll(filepath.Join(dest, "textos", "txt"), 0o755)
	writeFile(t, filepath.Join(dest, "textos", "txt", "nota.txt"), "velho")
	writeFile(t, filepath.Join(src, "nota.txt"), "novo")
	plan := planFor(t, src, dest, DefaultOptions())
	moves := movesOf(plan)
	if len(moves) != 1 || moves[0].Destination != filepath.Join(dest, "textos", "txt", "nota (2).txt") {
		t.Fatalf("esperava renomeação com sufixo: %+v", moves)
	}
}

func TestTwoSourcesSameNameGetUniqueTargets(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(filepath.Join(src, "sub"), 0o755)
	writeFile(t, filepath.Join(src, "a.txt"), "um")
	writeFile(t, filepath.Join(src, "sub", "a.txt"), "dois")
	plan := planFor(t, src, filepath.Join(t.TempDir(), "dst"), DefaultOptions())
	names := map[string]bool{}
	for _, m := range movesOf(plan) {
		names[filepath.Base(m.Destination)] = true
	}
	if !names["a.txt"] || !names["a (2).txt"] {
		t.Fatalf("esperava a.txt e a (2).txt: %v", names)
	}
}

func TestEmptyDirsRemoved(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(src, 0o755)
	os.MkdirAll(filepath.Join(src, "vazia"), 0o755)
	writeFile(t, filepath.Join(src, "a.txt"), "x")
	plan := planFor(t, src, filepath.Join(t.TempDir(), "dst"), DefaultOptions())
	found := false
	for _, op := range plan.Operations {
		if op.Kind == DeleteEmptyDir && op.Source == filepath.Join(src, "vazia") {
			found = true
		}
	}
	if !found {
		t.Fatal("esperava operação DeleteEmptyDir para a pasta vazia")
	}
}

func TestRootNeverRemoved(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(src, 0o755)
	plan := planFor(t, src, filepath.Join(t.TempDir(), "dst"), DefaultOptions())
	if len(plan.Operations) != 0 {
		t.Fatalf("raiz vazia não deveria gerar operações: %+v", plan.Operations)
	}
}

func TestLeftoverDirMoved(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	dest := filepath.Join(t.TempDir(), "dst")
	os.MkdirAll(src, 0o755)
	os.MkdirAll(filepath.Join(src, "pasta"), 0o755)
	writeFile(t, filepath.Join(src, "pasta", "x.xyzzy"), "x")
	opts := DefaultOptions()
	opts.MoveUnknownToOthers = false
	plan := planFor(t, src, dest, opts)
	var leftover []Operation
	for _, op := range plan.Operations {
		if op.Kind == MoveToOthers {
			leftover = append(leftover, op)
		}
	}
	if len(leftover) != 1 || leftover[0].Source != filepath.Join(src, "pasta") {
		t.Fatalf("esperava MoveToOthers da pasta: %+v", leftover)
	}
	if leftover[0].Destination != filepath.Join(dest, "Outros", "pasta") {
		t.Fatalf("destino da pasta restante inesperado: %+v", leftover[0].Destination)
	}
}

func TestDepDirsRemovedAndContentsIgnored(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(filepath.Join(src, "node_modules", "pkg"), 0o755)
	writeFile(t, filepath.Join(src, "node_modules", "pkg", "i.js"), "js")
	writeFile(t, filepath.Join(src, "a.txt"), "x")
	opts := DefaultOptions()
	opts.CleanDependencyDirs = true
	plan := planFor(t, src, filepath.Join(t.TempDir(), "dst"), opts)

	found := false
	for _, op := range plan.Operations {
		if op.Kind == RemoveDepDir && op.Source == filepath.Join(src, "node_modules") {
			found = true
		}
	}
	if !found {
		t.Fatal("esperava operação RemoveDepDir")
	}
	moves := movesOf(plan)
	if len(moves) != 1 || moves[0].Source != filepath.Join(src, "a.txt") {
		t.Fatalf("i.js deveria ter sido ignorado: %+v", moves)
	}
	for _, op := range plan.Operations {
		if op.Kind != RemoveDepDir &&
			(op.Source == filepath.Join(src, "node_modules") ||
				isUnderAny(op.Source, map[string]struct{}{filepath.Join(src, "node_modules"): {}})) {
			t.Fatalf("operação indevida em node_modules: %+v", op)
		}
	}
}

func TestValidationErrors(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	sub := filepath.Join(src, "sub")
	os.MkdirAll(sub, 0o755)

	cases := []struct {
		name string
		src  string
		dst  string
	}{
		{"origem == destino", src, src},
		{"destino dentro da origem", src, sub},
		{"origem dentro do destino", sub, src},
		{"origem não existe", filepath.Join(t.TempDir(), "nao-existe"), src},
	}
	for _, tc := range cases {
		if _, _, err := ValidatePaths(tc.src, tc.dst); err == nil {
			t.Errorf("%s: esperava erro", tc.name)
		}
	}
}
