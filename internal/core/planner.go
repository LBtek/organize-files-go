package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/LBtek/organize-files/internal/fsutil"
)

// OrganizeOptions controla o comportamento da organização.
type OrganizeOptions struct {
	Deduplicate         bool // compara conteúdo e remove duplicados
	PermanentDelete     bool // false = lixeira; true = exclusão definitiva
	SameNameOnly        bool // só considera duplicado se o nome for igual
	MoveUnknownToOthers bool // extensões desconhecidas → "Outros"
	RemoveEmptyDirs     bool // remove pastas que ficarem vazias
	MoveLeftoverDirs    bool // pastas com conteúdo restante → "Outros"
	CleanDependencyDirs bool // remove node_modules, .venv, etc.
	ExtensionSubfolders bool // "imagens/jpg" em vez de só "imagens"
}

// DefaultOptions retorna as opções padrão (seguras).
func DefaultOptions() OrganizeOptions {
	return OrganizeOptions{
		Deduplicate:         true,
		MoveUnknownToOthers: true,
		RemoveEmptyDirs:     true,
		MoveLeftoverDirs:    true,
		ExtensionSubfolders: true,
	}
}

// ValidationError indica caminhos inválidos ou combinações perigosas.
type ValidationError struct{ msg string }

// Error implementa a interface error.
func (e *ValidationError) Error() string { return e.msg }

// ValidatePaths valida e normaliza os caminhos, recusando combinações
// perigosas (origem = destino, destino dentro da origem, etc.).
func ValidatePaths(source, destination string) (string, string, error) {
	src := fsutil.Resolve(source)
	dst := fsutil.Resolve(destination)
	info, err := os.Stat(src)
	if err != nil || !info.IsDir() {
		return "", "", &ValidationError{
			msg: fmt.Sprintf("a pasta de origem não existe ou não é um diretório: %s", src),
		}
	}
	if src == dst {
		return "", "", &ValidationError{msg: "origem e destino devem ser pastas diferentes"}
	}
	if fsutil.IsWithin(dst, src) {
		return "", "", &ValidationError{msg: "o destino não pode estar dentro da origem (causaria um loop)"}
	}
	if fsutil.IsWithin(src, dst) {
		return "", "", &ValidationError{msg: "a origem não pode estar dentro do destino"}
	}
	return src, dst, nil
}

// buildPlan monta o plano de operações a partir da varredura e do índice do
// destino — análise pura, sem alterar nada no disco.
func buildPlan(ctx context.Context, source, destination string, files []FileEntry,
	dirs []string, index *DestinationIndex, opts OrganizeOptions, progress ProgressFunc) (Plan, error) {

	plan := Plan{FilesFound: len(files), Hashes: map[string]string{}}
	dupKind := TrashDuplicate
	if opts.PermanentDelete {
		dupKind = DeleteDuplicate
	}

	// pastas de dependências são removidas por inteiro; o conteúdo é ignorado
	depDirs := map[string]struct{}{}
	if opts.CleanDependencyDirs {
		for _, d := range dirs {
			if _, ok := DepDirNames[filepath.Base(d)]; ok {
				depDirs[d] = struct{}{}
			}
		}
	}

	active := make([]FileEntry, 0, len(files))
	for _, f := range files {
		if isUnderAny(f.Path, depDirs) {
			continue
		}
		active = append(active, f)
	}

	// 1) hashes de conteúdo (necessários para detectar duplicados reais)
	paths := make([]string, 0, len(active))
	for _, f := range active {
		paths = append(paths, f.Path)
	}
	if opts.Deduplicate && len(paths) > 0 {
		if progress != nil {
			progress(0, 0, fmt.Sprintf("Comparando conteúdo de %d arquivos...", len(paths)))
		}
		plan.Hashes = hashFiles(ctx, paths, 0, progress)
	}

	dupSet := map[string]struct{}{}
	var duplicates []Operation

	// 2) duplicados internos: mesmo conteúdo dentro da própria origem
	if opts.Deduplicate {
		byHash := map[string][]FileEntry{}
		for _, f := range active {
			if h := plan.Hashes[f.Path]; h != "" {
				byHash[h] = append(byHash[h], f)
			}
		}
		// ordenação determinística para evitar ordem não reprodutível dos mapas
		hashes := make([]string, 0, len(byHash))
		for h := range byHash {
			hashes = append(hashes, h)
		}
		sort.Strings(hashes)
		for _, h := range hashes {
			group := byHash[h]
			if len(group) < 2 {
				continue
			}
			// mantém o mais antigo; desempate: caminho mais curto e depois alfabético
			sort.Slice(group, func(i, j int) bool {
				if group[i].ModTimeN != group[j].ModTimeN {
					return group[i].ModTimeN < group[j].ModTimeN
				}
				if len(group[i].Path) != len(group[j].Path) {
					return len(group[i].Path) < len(group[j].Path)
				}
				return group[i].Path < group[j].Path
			})
			for _, dup := range group[1:] {
				duplicates = append(duplicates, Operation{Kind: dupKind, Source: dup.Path, Size: dup.Size})
				dupSet[dup.Path] = struct{}{}
			}
		}
	}

	// 3) destino de cada arquivo restante
	var moves []Operation
	plannedTargets := map[string]struct{}{}
	for _, f := range active {
		if _, isDup := dupSet[f.Path]; isDup {
			continue
		}
		digest := plan.Hashes[f.Path]

		// duplicado de algo que já está no destino?
		if opts.Deduplicate && digest != "" && len(index.ByHash) > 0 {
			matches := index.ByHash[digest]
			if opts.SameNameOnly {
				filtered := make([]string, 0, len(matches))
				for _, rel := range matches {
					if filepath.Base(rel) == filepath.Base(f.Path) {
						filtered = append(filtered, rel)
					}
				}
				matches = filtered
			}
			if len(matches) > 0 {
				duplicates = append(duplicates, Operation{Kind: dupKind, Source: f.Path, Size: f.Size})
				dupSet[f.Path] = struct{}{}
				continue
			}
		}

		var targetDir string
		if f.Category == "" {
			if !opts.MoveUnknownToOthers {
				continue // fica onde está
			}
			targetDir = filepath.Join(destination, OtherCategory)
		} else {
			targetDir = filepath.Join(destination, f.Category)
			if opts.ExtensionSubfolders {
				targetDir = filepath.Join(targetDir, f.Ext)
			}
		}
		target := fsutil.UniqueDestination(filepath.Join(targetDir, filepath.Base(f.Path)), plannedTargets)
		plannedTargets[target] = struct{}{}
		moves = append(moves, Operation{Kind: Move, Source: f.Path, Destination: target, Size: f.Size})
	}

	// 4) pastas: remover as vazias e mover as "sobras"
	handled := map[string]struct{}{}
	for p := range dupSet {
		handled[p] = struct{}{}
	}
	for _, m := range moves {
		handled[m.Source] = struct{}{}
	}
	remaining := map[string]struct{}{}
	for _, f := range active {
		if _, ok := handled[f.Path]; !ok {
			remaining[f.Path] = struct{}{}
		}
	}

	var activeDirs []string
	for _, d := range dirs {
		if d == source || isUnderAny(d, depDirs) {
			continue
		}
		if _, isDep := depDirs[d]; isDep {
			continue
		}
		activeDirs = append(activeDirs, d)
	}

	children := map[string][]string{}
	filesByDir := map[string][]FileEntry{}
	for _, d := range activeDirs {
		children[filepath.Dir(d)] = append(children[filepath.Dir(d)], d)
	}
	for _, f := range active {
		filesByDir[filepath.Dir(f.Path)] = append(filesByDir[filepath.Dir(f.Path)], f)
	}

	// de baixo para cima: uma pasta "fica vazia" quando não tem arquivos que
	// permaneçam e todas as subpastas também ficam vazias
	sort.Slice(activeDirs, func(i, j int) bool { return pathDepth(activeDirs[i]) > pathDepth(activeDirs[j]) })
	isEmptyAfter := map[string]bool{}
	for _, d := range activeDirs {
		hasRemaining := false
		for _, f := range filesByDir[d] {
			if _, ok := remaining[f.Path]; ok {
				hasRemaining = true
				break
			}
		}
		kidsEmpty := true
		for _, kid := range children[d] {
			if !isEmptyAfter[kid] {
				kidsEmpty = false
				break
			}
		}
		isEmptyAfter[d] = !hasRemaining && kidsEmpty
	}

	// pastas de dependências e, de cima para baixo, as "sobras" mais externas
	dirOps := make([]Operation, 0, len(depDirs)+len(activeDirs))
	for _, dep := range sortedKeys(depDirs) {
		dirOps = append(dirOps, Operation{Kind: RemoveDepDir, Source: dep})
	}
	movedSubtrees := map[string]struct{}{}
	sort.Slice(activeDirs, func(i, j int) bool { return pathDepth(activeDirs[i]) < pathDepth(activeDirs[j]) })
	for _, d := range activeDirs {
		if isUnderAny(d, movedSubtrees) {
			continue
		}
		if isEmptyAfter[d] {
			if opts.RemoveEmptyDirs {
				dirOps = append(dirOps, Operation{Kind: DeleteEmptyDir, Source: d})
			}
		} else if opts.MoveLeftoverDirs {
			target := fsutil.UniqueDestination(
				filepath.Join(destination, OtherCategory, filepath.Base(d)), plannedTargets)
			plannedTargets[target] = struct{}{}
			dirOps = append(dirOps, Operation{Kind: MoveToOthers, Source: d, Destination: target})
			movedSubtrees[d] = struct{}{}
		}
	}

	plan.Operations = append(plan.Operations, moves...)
	plan.Operations = append(plan.Operations, duplicates...)
	plan.Operations = append(plan.Operations, dirOps...)
	plan.Duplicates = len(duplicates)
	for _, op := range duplicates {
		plan.BytesReclaimable += op.Size
	}
	return plan, nil
}

// pathDepth conta o número de componentes do caminho (mais fundo = maior).
func pathDepth(p string) int {
	return strings.Count(filepath.Clean(p), string(filepath.Separator))
}

// isUnderAny retorna true se `path` está dentro (ou é igual) a algum item do
// conjunto — usado para pastas de dependências e subárvores já movidas.
func isUnderAny(path string, set map[string]struct{}) bool {
	for parent := range set {
		if fsutil.IsWithin(path, parent) {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
