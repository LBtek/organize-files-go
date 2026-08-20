package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func buildSample(source string) {
	os.MkdirAll(filepath.Join(source, "fotos"), 0o755)
	os.MkdirAll(filepath.Join(source, "docs"), 0o755)
	os.MkdirAll(filepath.Join(source, "lixo"), 0o755)
	os.MkdirAll(filepath.Join(source, "vazia"), 0o755)
	os.MkdirAll(filepath.Join(source, "node_modules", "pkg"), 0o755)
	os.WriteFile(filepath.Join(source, "fotos", "a.jpg"), []byte("imagem-1"), 0o644)
	os.WriteFile(filepath.Join(source, "docs", "nota.txt"), []byte("texto-1"), 0o644)
	os.WriteFile(filepath.Join(source, "docs", "copia.txt"), []byte("texto-1"), 0o644)
	os.WriteFile(filepath.Join(source, "lixo", "dado.xyzzy"), []byte("desconhecido"), 0o644)
	os.WriteFile(filepath.Join(source, "node_modules", "pkg", "index.js"), []byte("js"), 0o644)
}

func checkContent(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("arquivo esperado não encontrado: %v", err)
	}
	if string(data) != want {
		t.Errorf("conteúdo de %s = %q; want %q", path, data, want)
	}
}

func TestFullRun(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "origem")
	dest := filepath.Join(root, "destino")
	buildSample(source)

	opts := DefaultOptions()
	opts.CleanDependencyDirs = true
	org, err := NewOrganizer(source, dest, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	plan, err := org.Analyze(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// a análise NÃO altera a origem
	if _, err := os.Stat(filepath.Join(source, "fotos", "a.jpg")); err != nil {
		t.Fatal("análise não deveria alterar a origem:", err)
	}

	report := org.Execute(ctx, &plan)
	if report.Failed > 0 {
		t.Fatalf("falhas na execução: %v", report.Failures)
	}

	// arquivos movidos para as categorias corretas
	checkContent(t, filepath.Join(dest, "imagens", "jpg", "a.jpg"), "imagem-1")
	checkContent(t, filepath.Join(dest, "textos", "txt", "nota.txt"), "texto-1")
	checkContent(t, filepath.Join(dest, "Outros", "dado.xyzzy"), "desconhecido")

	// duplicado e pasta de dependências saíram da origem (lixeira real)
	if _, err := os.Stat(filepath.Join(source, "docs", "copia.txt")); !os.IsNotExist(err) {
		t.Error("duplicado deveria ter saído da origem")
	}
	if _, err := os.Stat(filepath.Join(source, "node_modules")); !os.IsNotExist(err) {
		t.Error("pasta de dependências deveria ter sido removida")
	}
	// pastas que ficaram vazias foram removidas
	for _, d := range []string{"vazia", "docs", "lixo", "fotos"} {
		if _, err := os.Stat(filepath.Join(source, d)); !os.IsNotExist(err) {
			t.Errorf("pasta %q deveria ter sido removida", d)
		}
	}
	// manifesto do destino gravado
	if _, err := os.Stat(filepath.Join(dest, manifestName)); err != nil {
		t.Error("manifesto do destino não foi gravado:", err)
	}

	// segunda análise: nada mais a fazer
	plan2, err := org.Analyze(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan2.Operations) != 0 {
		t.Errorf("segunda análise deveria estar vazia, veio %d operações", len(plan2.Operations))
	}
}

func TestPermanentDeleteMode(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "origem")
	os.MkdirAll(source, 0o755)
	os.WriteFile(filepath.Join(source, "a.txt"), []byte("mesmo"), 0o644)
	os.WriteFile(filepath.Join(source, "b.txt"), []byte("mesmo"), 0o644)

	opts := DefaultOptions()
	opts.PermanentDelete = true
	org, err := NewOrganizer(source, filepath.Join(root, "destino"), opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	plan, err := org.Analyze(ctx)
	if err != nil {
		t.Fatal(err)
	}
	report := org.Execute(ctx, &plan)
	if report.Failed > 0 {
		t.Fatalf("falhas: %v", report.Failures)
	}
	if _, err := os.Stat(filepath.Join(source, "b.txt")); !os.IsNotExist(err) {
		t.Error("duplicado deveria ter sido excluído permanentemente")
	}
	checkContent(t, filepath.Join(org.Destination, "textos", "txt", "a.txt"), "mesmo")
}

func TestAnalyzeCancelled(t *testing.T) {
	source := filepath.Join(t.TempDir(), "origem")
	os.MkdirAll(source, 0o755)
	os.WriteFile(filepath.Join(source, "a.txt"), []byte("x"), 0o644)

	org, err := NewOrganizer(source, filepath.Join(t.TempDir(), "destino"), DefaultOptions(), nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := org.Analyze(ctx); err == nil {
		t.Fatal("esperava erro de cancelamento")
	}
}

func TestDuplicateAgainstDestinationKeepsDestCopy(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "origem")
	dest := filepath.Join(root, "destino")
	os.MkdirAll(source, 0o755)
	os.MkdirAll(dest, 0o755)
	os.WriteFile(filepath.Join(dest, "foto.jpg"), []byte("mesma-imagem"), 0o644)
	os.WriteFile(filepath.Join(source, "outra.jpg"), []byte("mesma-imagem"), 0o644)

	org, err := NewOrganizer(source, dest, DefaultOptions(), nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	plan, err := org.Analyze(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Duplicates != 1 {
		t.Fatalf("esperava 1 duplicado, veio %d", plan.Duplicates)
	}
	report := org.Execute(ctx, &plan)
	if report.Failed > 0 {
		t.Fatalf("falhas: %v", report.Failures)
	}
	// cópia do destino preservada
	checkContent(t, filepath.Join(dest, "foto.jpg"), "mesma-imagem")
	// origem vazia (arquivo duplicado foi para a lixeira real)
	if _, err := os.Stat(filepath.Join(source, "outra.jpg")); !os.IsNotExist(err) {
		t.Error("duplicado deveria ter saído da origem")
	}
}
