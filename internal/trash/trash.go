// Package trash envia itens para a lixeira do sistema com fallback seguro.
//
// A exclusão definitiva nunca acontece por acidente: se a lixeira do sistema
// falhar, o executor usa uma lixeira local (destino/.lixeira-organizador).
package trash

import (
	"os"
	"path/filepath"

	"github.com/LBtek/organize-files/internal/fsutil"
)

// LocalTrashName é a pasta de lixeira local usada como fallback.
const LocalTrashName = ".lixeira-organizador"

// Error indica que a lixeira do sistema não está disponível para o item.
type Error struct{ Reason string }

// Error implementa a interface error.
func (e *Error) Error() string { return "lixeira do sistema indisponível: " + e.Reason }

// Trash envia `path` para a lixeira do sistema (XDG no Linux, ~/.Trash no
// macOS). Em plataformas sem suporte, retorna *Error — o executor então usa
// a lixeira local, e o item nunca é excluído à força.
func Trash(path string) error {
	if _, err := os.Lstat(path); err != nil {
		if os.IsNotExist(err) {
			return nil // idempotente: nada a fazer
		}
		return err
	}
	return trashPlatform(path)
}

// MoveToLocalTrash move um item para <root>/.lixeira-organizador/ — fallback
// seguro quando a lixeira do sistema não está disponível (ex.: arquivos em
// outra partição sem pasta .Trash-UID).
func MoveToLocalTrash(item, root string) (string, error) {
	dir := filepath.Join(root, LocalTrashName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	target := fsutil.UniqueDestination(filepath.Join(dir, filepath.Base(item)), map[string]struct{}{})
	info, err := os.Lstat(item)
	if err != nil {
		return "", err
	}
	if info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		return target, fsutil.MoveDir(item, target)
	}
	return target, fsutil.MoveFile(item, target)
}
