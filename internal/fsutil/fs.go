// Package fsutil contém operações de sistema de arquivos seguras e portáteis.
package fsutil

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Resolve resolve links simbólicos quando possível e normaliza o caminho.
func Resolve(path string) string {
	if r, err := filepath.EvalSymlinks(path); err == nil {
		return r
	}
	if abs, err := filepath.Abs(path); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(path)
}

// IsWithin retorna true se `path` está dentro de `parent` (ou é igual a ele).
func IsWithin(path, parent string) bool {
	rel, err := filepath.Rel(parent, path)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// MoveFile move um arquivo: rename atômico no mesmo dispositivo; entre
// dispositivos, copia (preservando modo e mtime) e remove a origem.
func MoveFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	// rename falhou (ex.: dispositivo diferente) — tenta copiar + remover
	if _, serr := os.Stat(src); serr != nil {
		return serr // origem sumiu — nada a fazer
	}
	if _, derr := os.Stat(dst); derr == nil {
		return fmt.Errorf("destino já existe: %s", dst)
	}
	if err := copyFile(src, dst); err != nil {
		return err
	}
	return os.Remove(src)
}

// MoveDir move uma pasta inteira (rename no mesmo dispositivo; copia+remove
// entre dispositivos).
func MoveDir(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if _, serr := os.Stat(src); serr != nil {
		return serr
	}
	if _, derr := os.Stat(dst); derr == nil {
		return fmt.Errorf("destino já existe: %s", dst)
	}
	if err := copyDir(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

// UniqueDestination garante um caminho livre, adicionando " (2)", " (3)", ...
// Considera tanto o que já existe em disco quanto os destinos reservados
// por outras operações planejadas.
func UniqueDestination(target string, reserved map[string]struct{}) string {
	candidate := target
	for n := 2; ; n++ {
		if _, used := reserved[candidate]; used {
			candidate = withSuffix(target, n)
			continue
		}
		if _, err := os.Lstat(candidate); err == nil {
			candidate = withSuffix(target, n)
			continue
		}
		return candidate
	}
}

func withSuffix(target string, n int) string {
	ext := filepath.Ext(target)
	stem := strings.TrimSuffix(target, ext)
	return fmt.Sprintf("%s (%d)%s", stem, n, ext)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(dst)
		return err
	}
	// preserva o mtime: mantém o índice do destino válido após a cópia
	return os.Chtimes(dst, info.ModTime(), info.ModTime())
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil // não copia links simbólicos
		}
		rel, rerr := filepath.Rel(src, path)
		if rerr != nil {
			return rerr
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}
