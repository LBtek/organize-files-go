package core

import (
	"context"
	"os"
	"path/filepath"
)

// ProgressFunc reporta progresso: (done, total, message). total == 0 indica
// progresso indeterminado.
type ProgressFunc func(done, total int, message string)

// Organizer é a fachada de alto nível: Analyze() monta o plano (sem alterar
// nada) e Execute() aplica o plano com segurança.
type Organizer struct {
	Source      string
	Destination string
	Options     OrganizeOptions
	Progress    ProgressFunc
	Warnings    []string // avisos da varredura (permissões, etc.)

	index *DestinationIndex
}

// NewOrganizer valida os caminhos e cria o organizador.
func NewOrganizer(source, destination string, opts OrganizeOptions, progress ProgressFunc) (*Organizer, error) {
	src, dst, err := ValidatePaths(source, destination)
	if err != nil {
		return nil, err
	}
	return &Organizer{
		Source:      src,
		Destination: dst,
		Options:     opts,
		Progress:    progress,
		index:       NewDestinationIndex(dst),
	}, nil
}

// Analyze varre a origem, atualiza o índice do destino e monta o plano.
// Não altera nenhum arquivo.
func (o *Organizer) Analyze(ctx context.Context) (Plan, error) {
	if ctx.Err() != nil {
		return Plan{}, ctx.Err()
	}
	scan, err := scanTree(ctx, o.Source, o.Progress)
	if err != nil {
		return Plan{}, err
	}
	o.Warnings = scan.Warnings

	o.index.Load()
	if err := o.index.Refresh(ctx, o.Progress); err != nil {
		return Plan{}, err
	}
	return buildPlan(ctx, o.Source, o.Destination, scan.Files, scan.Dirs,
		o.index, o.Options, o.Progress)
}

// Execute aplica o plano e atualiza o índice do destino apenas com os
// movimentos que realmente aconteceram, reutilizando os hashes da análise.
func (o *Organizer) Execute(ctx context.Context, plan *Plan) ExecutionReport {
	exec := NewExecutor(o.Options, o.Destination, o.Progress)
	report := exec.Run(ctx, plan)

	for _, op := range report.Moved {
		digest := plan.Hashes[op.Source]
		if digest == "" || op.Destination == "" {
			continue
		}
		if info, err := os.Stat(op.Destination); err == nil {
			if rel, rerr := filepath.Rel(o.Destination, op.Destination); rerr == nil {
				o.index.ApplyUpdate(filepath.ToSlash(rel), IndexedFile{
					Size:    info.Size(),
					ModTime: info.ModTime().UnixNano(),
					Hash:    digest,
				})
			}
		}
	}
	if err := o.index.Save(); err != nil {
		report.Failed++
		report.Failures = append(report.Failures, "índice do destino: "+err.Error())
	}
	return report
}
