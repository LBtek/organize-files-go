//go:build darwin

package trash

import (
	"os"
	"path/filepath"

	"github.com/LBtek/organize-files/internal/fsutil"
)

// trashDarwin move o item para ~/.Trash (sem metadados, como o Finder faz
// para arquivos simples).
func trashDarwin(path string) error {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return &Error{Reason: "sem diretório home"}
	}
	trashDir := filepath.Join(home, ".Trash")
	if err := os.MkdirAll(trashDir, 0o700); err != nil {
		return &Error{Reason: err.Error()}
	}
	target := fsutil.UniqueDestination(filepath.Join(trashDir, filepath.Base(path)), map[string]struct{}{})
	info, lerr := os.Lstat(path)
	if lerr != nil {
		return &Error{Reason: lerr.Error()}
	}
	if info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		if err := fsutil.MoveDir(path, target); err != nil {
			return &Error{Reason: err.Error()}
		}
		return nil
	}
	if err := fsutil.MoveFile(path, target); err != nil {
		return &Error{Reason: err.Error()}
	}
	return nil
}

// trashPlatform envia um item para a lixeira do sistema (implementação macOS).
func trashPlatform(path string) error {
	return trashDarwin(path)
}
