//go:build linux

package trash

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/LBtek/organize-files/internal/fsutil"
)

// trashLinux implementa a especificação XDG Trash.
func trashLinux(path string) error {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return &Error{Reason: "sem diretório home"}
	}
	trashDir := filepath.Join(home, ".local", "share", "Trash")
	if base := os.Getenv("XDG_DATA_HOME"); base != "" {
		trashDir = filepath.Join(base, "Trash")
	}

	// cria a estrutura da lixeira antes de comparar dispositivos
	filesDir := filepath.Join(trashDir, "files")
	infoDir := filepath.Join(trashDir, "info")
	if err := os.MkdirAll(filesDir, 0o700); err != nil {
		return &Error{Reason: err.Error()}
	}
	if err := os.MkdirAll(infoDir, 0o700); err != nil {
		return &Error{Reason: err.Error()}
	}

	// arquivos em outra partição usam a lixeira da própria partição
	if !sameDevice(path, trashDir) {
		mount := mountPoint(path)
		alt := filepath.Join(mount, fmt.Sprintf(".Trash-%d", os.Getuid()))
		if alt != trashDir && isWritableDir(alt) {
			trashDir = alt
		} else {
			return &Error{Reason: fmt.Sprintf("arquivo em outro dispositivo (montado em %s)", mount)}
		}
	}
	return moveToXDG(path, trashDir)
}

// moveToXDG move um item para trashDir/files com metadados em trashDir/info.
func moveToXDG(path, trashDir string) error {
	filesDir := filepath.Join(trashDir, "files")
	infoDir := filepath.Join(trashDir, "info")
	if err := os.MkdirAll(filesDir, 0o700); err != nil {
		return &Error{Reason: err.Error()}
	}
	if err := os.MkdirAll(infoDir, 0o700); err != nil {
		return &Error{Reason: err.Error()}
	}
	target := fsutil.UniqueDestination(filepath.Join(filesDir, filepath.Base(path)), map[string]struct{}{})
	name := filepath.Base(target)

	info := fmt.Sprintf("[Trash Info]\nPath=%s\nDeletionDate=%s\n",
		escapePath(path), time.Now().Format("2006-01-02T15:04:05"))
	infoPath := filepath.Join(infoDir, name+".trashinfo")
	if err := os.WriteFile(infoPath, []byte(info), 0o600); err != nil {
		return &Error{Reason: err.Error()}
	}
	if err := os.Rename(path, target); err != nil {
		os.Remove(infoPath) // desfaz o metadata se o movimento falhar
		return &Error{Reason: err.Error()}
	}
	return nil
}

// escapePath codifica o caminho original conforme o spec XDG (RFC 3986).
func escapePath(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
			c == '/' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func sameDevice(a, b string) bool {
	var sa, sb syscall.Stat_t
	if syscall.Stat(a, &sa) != nil {
		return false
	}
	if syscall.Stat(b, &sb) != nil {
		return false
	}
	return sa.Dev == sb.Dev
}

func devOf(path string) (uint64, bool) {
	var st syscall.Stat_t
	if syscall.Stat(path, &st) != nil {
		return 0, false
	}
	return uint64(st.Dev), true
}

// mountPoint encontra o ponto de montagem que contém `path`.
func mountPoint(path string) string {
	dev, ok := devOf(path)
	if !ok {
		return filepath.Dir(path)
	}
	cur := filepath.Dir(path)
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return cur
		}
		d, ok2 := devOf(parent)
		if !ok2 || d != dev {
			return cur
		}
		cur = parent
	}
}

func isWritableDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	return syscall.Access(path, 2) == nil // W_OK
}

// trashPlatform envia um item para a lixeira do sistema (implementação Linux).
func trashPlatform(path string) error {
	return trashLinux(path)
}
