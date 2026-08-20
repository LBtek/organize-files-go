package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/LBtek/organize-files/internal/trash"
)

const (
	manifestName    = ".file-organizer-index.json"
	manifestVersion = 1
)

// IndexedFile descreve um arquivo do destino com hash conhecido.
type IndexedFile struct {
	Size    int64  `json:"size"`
	ModTime int64  `json:"mtime_ns"`
	Hash    string `json:"hash"`
}

// DestinationIndex é o índice persistente de conteúdo do destino. Guarda
// (tamanho, mtime, hash) de cada arquivo em um manifesto JSON dentro do
// próprio destino; nas análises seguintes, arquivos cujo tamanho+mtime não
// mudaram reutilizam o hash — análise muito mais rápida e ainda exata.
type DestinationIndex struct {
	Root         string
	ManifestPath string
	Entries      map[string]IndexedFile // caminho relativo → dados
	ByHash       map[string][]string    // hash → caminhos relativos
}

// NewDestinationIndex cria o índice para um diretório de destino.
func NewDestinationIndex(root string) *DestinationIndex {
	return &DestinationIndex{
		Root:         root,
		ManifestPath: filepath.Join(root, manifestName),
		Entries:      map[string]IndexedFile{},
		ByHash:       map[string][]string{},
	}
}

// Load carrega o manifesto. Arquivo ausente ou corrompido → índice vazio.
func (idx *DestinationIndex) Load() {
	data, err := os.ReadFile(idx.ManifestPath)
	if err != nil {
		return
	}
	var payload struct {
		Version int                    `json:"version"`
		Entries map[string]IndexedFile `json:"entries"`
	}
	if json.Unmarshal(data, &payload) != nil || payload.Version != manifestVersion {
		return
	}
	for rel, meta := range payload.Entries {
		if rel == "" || meta.Hash == "" {
			continue
		}
		idx.Entries[rel] = meta
		idx.ByHash[meta.Hash] = append(idx.ByHash[meta.Hash], rel)
	}
}

// Save grava o manifesto com substituição atômica (nunca corrompe o anterior).
func (idx *DestinationIndex) Save() error {
	payload := struct {
		Version int                    `json:"version"`
		Entries map[string]IndexedFile `json:"entries"`
	}{manifestVersion, idx.Entries}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	tmp := idx.ManifestPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, idx.ManifestPath)
}

// Refresh varre o destino e recalcula apenas os hashes de arquivos
// novos/alterados (os demais reutilizam o hash do manifesto).
func (idx *DestinationIndex) Refresh(ctx context.Context, progress ProgressFunc) error {
	if info, err := os.Stat(idx.Root); err != nil || !info.IsDir() {
		idx.Entries = map[string]IndexedFile{}
		idx.ByHash = map[string][]string{}
		return nil
	}
	current := map[string]IndexedFile{}
	var pending []string

	err := filepath.WalkDir(idx.Root, func(path string, entry fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == trash.LocalTrashName {
				return fs.SkipDir // lixeira local nunca é indexada
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if entry.Name() == manifestName {
			return nil
		}
		info, ierr := entry.Info()
		if ierr != nil || !info.Mode().IsRegular() {
			return nil
		}
		rel, rerr := filepath.Rel(idx.Root, path)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if old, ok := idx.Entries[rel]; ok &&
			old.Size == info.Size() && old.ModTime == info.ModTime().UnixNano() {
			current[rel] = old // reutiliza o hash já calculado
		} else {
			current[rel] = IndexedFile{Size: info.Size(), ModTime: info.ModTime().UnixNano()}
			pending = append(pending, path)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if len(pending) > 0 {
		if progress != nil {
			progress(0, 0, fmt.Sprintf("Indexando destino: %d arquivos novos/alterados...", len(pending)))
		}
		hashes := hashFiles(ctx, pending, 0, progress)
		for rel, meta := range current {
			if meta.Hash == "" {
				meta.Hash = hashes[filepath.Join(idx.Root, filepath.FromSlash(rel))]
				current[rel] = meta
			}
		}
	}

	idx.Entries = map[string]IndexedFile{}
	idx.ByHash = map[string][]string{}
	for rel, meta := range current {
		if meta.Hash == "" {
			continue
		}
		idx.Entries[rel] = meta
		idx.ByHash[meta.Hash] = append(idx.ByHash[meta.Hash], rel)
	}
	return idx.Save()
}

// ApplyUpdate registra um arquivo recém-movido para o destino, com hash já
// conhecido da análise (evita re-hashar na próxima execução).
func (idx *DestinationIndex) ApplyUpdate(rel string, entry IndexedFile) {
	if old, ok := idx.Entries[rel]; ok {
		if bucket := idx.ByHash[old.Hash]; bucket != nil {
			for i, r := range bucket {
				if r == rel {
					idx.ByHash[old.Hash] = append(bucket[:i], bucket[i+1:]...)
					break
				}
			}
			if len(idx.ByHash[old.Hash]) == 0 {
				delete(idx.ByHash, old.Hash)
			}
		}
	}
	idx.Entries[rel] = entry
	idx.ByHash[entry.Hash] = append(idx.ByHash[entry.Hash], rel)
}
