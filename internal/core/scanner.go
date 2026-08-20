package core

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
)

// ScanResult reúne arquivos, pastas e avisos de uma varredura.
type ScanResult struct {
	Files    []FileEntry
	Dirs     []string
	Warnings []string
}

// scanTree varre a árvore uma única vez (filepath.WalkDir, ordem lexical),
// ignorando links simbólicos: evita loops e impede que o organizador mova ou
// apague dados fora da origem. `ctx` cancela a varredura.
func scanTree(ctx context.Context, root string, progress ProgressFunc) (ScanResult, error) {
	var result ScanResult
	count := 0

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			result.Warnings = append(result.Warnings, path+": "+err.Error())
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		// links simbólicos são ignorados (nem arquivos nem pastas)
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			result.Dirs = append(result.Dirs, path)
			return nil
		}
		info, ierr := entry.Info()
		if ierr != nil {
			result.Warnings = append(result.Warnings, path+": "+ierr.Error())
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		result.Files = append(result.Files, FileEntry{
			Path:     path,
			Size:     info.Size(),
			ModTimeN: info.ModTime().UnixNano(),
			Ext:      FileExtension(entry.Name()),
			Category: Categorize(entry.Name()),
		})
		count++
		if progress != nil && count%200 == 0 {
			progress(count, 0, fmt.Sprintf("Varrendo: %d arquivos encontrados...", count))
		}
		return nil
	})
	if err != nil {
		return result, err
	}
	if progress != nil {
		progress(len(result.Files), len(result.Files),
			fmt.Sprintf("Varredura concluída: %d arquivos, %d pastas.", len(result.Files), len(result.Dirs)))
	}
	return result, nil
}
