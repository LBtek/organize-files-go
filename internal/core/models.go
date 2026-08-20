// Package core implementa o motor do organizador de arquivos: varredura,
// categorização, deduplicação por conteúdo, planejamento e execução segura.
package core

import "fmt"

// OpKind identifica o tipo de uma operação planejada.
type OpKind int

const (
	// Move move um arquivo para a pasta da sua categoria.
	Move OpKind = iota
	// MoveToOthers move uma pasta restante para "Outros".
	MoveToOthers
	// TrashDuplicate envia um duplicado para a lixeira.
	TrashDuplicate
	// DeleteDuplicate exclui um duplicado permanentemente.
	DeleteDuplicate
	// DeleteEmptyDir remove uma pasta vazia.
	DeleteEmptyDir
	// RemoveDepDir remove uma pasta de dependências.
	RemoveDepDir
)

var opLabels = map[OpKind]string{
	Move:            "Mover",
	MoveToOthers:    "Mover p/ Outros",
	TrashDuplicate:  "Duplicado → Lixeira",
	DeleteDuplicate: "Duplicado → Excluir",
	DeleteEmptyDir:  "Remover pasta vazia",
	RemoveDepDir:    "Remover dependências",
}

// String retorna o rótulo amigável do tipo de operação.
func (k OpKind) String() string {
	if label, ok := opLabels[k]; ok {
		return label
	}
	return fmt.Sprintf("OpKind(%d)", k)
}

// FileEntry descreve um arquivo encontrado na varredura (somente metadados,
// nunca conteúdo — a memória permanece baixa mesmo em árvores enormes).
type FileEntry struct {
	Path     string // caminho absoluto
	Size     int64
	ModTimeN int64  // nanossegundos desde a época (determinístico)
	Ext      string // extensão normalizada: "jpg", "tar.gz"...
	Category string // "imagens", "pdf"... ou "" se desconhecida
}

// Operation é uma operação planejada, ainda não executada.
type Operation struct {
	Kind        OpKind
	Source      string
	Destination string // vazio quando não se aplica
	Size        int64
}

// Plan é o resultado da análise: operações + estatísticas.
type Plan struct {
	Operations       []Operation
	FilesFound       int
	Duplicates       int
	BytesReclaimable int64
	Hashes           map[string]string // caminho → hash (reutilizado na execução)
}

// Moves conta quantas operações de movimento existem no plano.
func (p *Plan) Moves() int {
	n := 0
	for _, op := range p.Operations {
		if op.Kind == Move {
			n++
		}
	}
	return n
}

// ExecutionReport resume a execução de um plano.
type ExecutionReport struct {
	Succeeded int
	Failed    int
	Cancelled bool
	Failures  []string
	Moved     []Operation // movimentos que realmente aconteceram
}

// OpLabel descreve uma operação de forma curta, para logs e progresso.
func OpLabel(op Operation) string {
	return op.Kind.String() + ": " + op.Source
}
