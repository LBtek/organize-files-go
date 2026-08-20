package core

import (
	"context"
	"os"
	"sort"

	"github.com/LBtek/organize-files/internal/fsutil"
	"github.com/LBtek/organize-files/internal/trash"
)

// TrashFunc envia um item para a lixeira (injetável para testes).
type TrashFunc func(path string) error

// Executor executa operações uma a uma, isolando falhas e respeitando a
// ordem de dependência. Uma falha nunca aborta as demais nem corrompe dados.
type Executor struct {
	PermanentDelete bool
	TrashFn         TrashFunc
	FallbackTrash   string // pasta raiz para a lixeira local (destino)
	Progress        ProgressFunc
}

// NewExecutor cria um executor para as opções fornecidas.
func NewExecutor(opts OrganizeOptions, fallbackTrash string, progress ProgressFunc) *Executor {
	return &Executor{
		PermanentDelete: opts.PermanentDelete,
		TrashFn:         trash.Trash,
		FallbackTrash:   fallbackTrash,
		Progress:        progress,
	}
}

// Run executa o plano e produz o relatório.
func (ex *Executor) Run(ctx context.Context, plan *Plan) ExecutionReport {
	report := ExecutionReport{}
	ops := orderOps(plan.Operations)
	total := len(ops)
	for i, op := range ops {
		if ctx.Err() != nil {
			report.Cancelled = true
			break
		}
		if err := ex.executeOne(op); err == nil {
			report.Succeeded++
			if op.Kind == Move || op.Kind == MoveToOthers {
				report.Moved = append(report.Moved, op)
			}
		} else {
			report.Failed++
			report.Failures = append(report.Failures, op.Source+": "+err.Error())
		}
		if ex.Progress != nil && ((i+1)%100 == 0 || i+1 == total) {
			ex.Progress(i+1, total, OpLabel(op))
		}
	}
	return report
}

func (ex *Executor) executeOne(op Operation) error {
	switch op.Kind {
	case Move, MoveToOthers:
		if _, err := os.Lstat(op.Source); err != nil {
			return nil // já foi movido/removido por outra operação — idempotente
		}
		if op.Kind == Move {
			return fsutil.MoveFile(op.Source, op.Destination)
		}
		return fsutil.MoveDir(op.Source, op.Destination)
	case TrashDuplicate, DeleteDuplicate, RemoveDepDir:
		if _, err := os.Lstat(op.Source); err != nil {
			return nil
		}
		return ex.remove(op.Source)
	case DeleteEmptyDir:
		if _, err := os.Lstat(op.Source); err != nil {
			return nil
		}
		return os.Remove(op.Source) // só remove se estiver vazia — seguro
	}
	return nil
}

// remove aplica a lixeira do sistema; se indisponível, usa a lixeira local.
// A exclusão definitiva só acontece no modo PermanentDelete.
func (ex *Executor) remove(path string) error {
	if ex.PermanentDelete {
		return removePermanent(path)
	}
	if err := ex.TrashFn(path); err == nil {
		return nil
	}
	if ex.FallbackTrash != "" {
		if _, lerr := trash.MoveToLocalTrash(path, ex.FallbackTrash); lerr == nil {
			return nil
		}
	}
	return &trash.Error{Reason: "lixeira indisponível"}
}

func removePermanent(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		return os.RemoveAll(path)
	}
	return os.Remove(path)
}

// orderOps ordena as operações por dependência: mover arquivos → duplicados →
// pastas → dependências → limpeza (pastas vazias mais profundas primeiro).
func orderOps(ops []Operation) []Operation {
	rank := map[OpKind]int{
		Move:            0,
		TrashDuplicate:  1,
		DeleteDuplicate: 1,
		MoveToOthers:    2,
		RemoveDepDir:    3,
		DeleteEmptyDir:  4,
	}
	sorted := append([]Operation(nil), ops...)
	sort.SliceStable(sorted, func(i, j int) bool {
		ri, rj := rank[sorted[i].Kind], rank[sorted[j].Kind]
		if ri != rj {
			return ri < rj
		}
		if sorted[i].Kind == DeleteEmptyDir {
			return pathDepth(sorted[i].Source) > pathDepth(sorted[j].Source)
		}
		return false
	})
	return sorted
}
