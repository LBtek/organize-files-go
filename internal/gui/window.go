// Package gui implementa a interface gráfica do Organizador de Arquivos
// usando Fyne (multiplataforma: Linux, macOS e Windows).
package gui

import (
	"context"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/LBtek/organize-files/internal/core"
)

const maxPreviewRows = 5000

type mainWindow struct {
	window fyne.Window
	prefs  fyne.Preferences

	sourceEntry *widget.Entry
	destEntry   *widget.Entry

	dedupCheck    *widget.Check
	sameNameCheck *widget.Check
	deleteMode    *widget.RadioGroup
	unknownCheck  *widget.Check
	extCheck      *widget.Check
	emptyCheck    *widget.Check
	leftoverCheck *widget.Check
	depCheck      *widget.Check

	analyzeButton *widget.Button
	executeButton *widget.Button
	cancelButton  *widget.Button

	progress *widget.ProgressBar
	status   *widget.Label
	summary  *widget.Label

	table        *widget.Table
	tableRows    []core.Operation
	filterSelect *widget.Select

	logText *widget.Entry

	organizer *core.Organizer
	plan      *core.Plan
	cancel    context.CancelFunc
	busy      bool
}

// ShowMainWindow constrói e exibe a janela principal.
func ShowMainWindow(a fyne.App) fyne.Window {
	w := a.NewWindow("Organizador de Arquivos")
	w.Resize(fyne.NewSize(1024, 720))
	s := &mainWindow{window: w, prefs: a.Preferences()}
	s.buildWidgets()
	s.restorePrefs()
	w.SetContent(s.buildContent())
	w.SetOnDropped(s.onWindowDrop)
	w.Show()
	return w
}

// ------------------------------------------------------------------ //
// Construção da interface                                            //
// ------------------------------------------------------------------ //

func (s *mainWindow) buildWidgets() {
	s.sourceEntry = widget.NewEntry()
	s.sourceEntry.SetPlaceHolder("Pasta a organizar (ex.: ~/Downloads)")
	s.destEntry = widget.NewEntry()
	s.destEntry.SetPlaceHolder("Pasta de destino (ex.: ~/Organizados)")

	s.sameNameCheck = widget.NewCheck("Considerar duplicado apenas se o nome for igual", nil)
	s.dedupCheck = widget.NewCheck("Remover arquivos duplicados (comparação por conteúdo)", func(on bool) {
		if on {
			s.sameNameCheck.Enable()
		} else {
			s.sameNameCheck.Disable()
		}
	})
	s.dedupCheck.SetChecked(true)
	s.deleteMode = widget.NewRadioGroup([]string{
		"Enviar duplicados para a lixeira (recomendado)",
		"Excluir duplicados permanentemente",
	}, nil)
	s.deleteMode.SetSelected("Enviar duplicados para a lixeira (recomendado)")
	s.deleteMode.Horizontal = true
	s.unknownCheck = widget.NewCheck("Mover arquivos desconhecidos para 'Outros'", nil)
	s.unknownCheck.SetChecked(true)
	s.extCheck = widget.NewCheck("Criar subpastas por extensão (ex.: imagens/jpg)", nil)
	s.extCheck.SetChecked(true)
	s.emptyCheck = widget.NewCheck("Remover pastas vazias após organizar", nil)
	s.emptyCheck.SetChecked(true)
	s.leftoverCheck = widget.NewCheck("Mover pastas restantes para 'Outros'", nil)
	s.leftoverCheck.SetChecked(true)
	s.depCheck = widget.NewCheck("Remover pastas de dependências (node_modules, .venv...)", nil)

	s.analyzeButton = widget.NewButton("Analisar", s.onAnalyze)
	s.executeButton = widget.NewButton("Executar", s.onExecute)
	s.executeButton.Disable()
	s.cancelButton = widget.NewButton("Cancelar", s.onCancel)
	s.cancelButton.Disable()

	s.progress = widget.NewProgressBar()
	s.status = widget.NewLabel("Pronto.")
	s.summary = widget.NewLabel("Selecione as pastas e clique em Analisar.")

	s.filterSelect = widget.NewSelect(filterOptions(), func(string) { s.refreshTable() })
	s.filterSelect.SetSelected("Todas as operações")

	s.logText = widget.NewEntry()
	s.logText.MultiLine = true
	s.logText.Wrapping = fyne.TextWrapWord
	s.logText.Disable() // somente leitura (log de atividades)
}

func (s *mainWindow) buildContent() fyne.CanvasObject {
	title := widget.NewLabelWithStyle("Organizador de Arquivos", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	subtitle := widget.NewLabel(
		"Organize arquivos por categoria e remova duplicados com segurança. " +
			"Nada é alterado até você clicar em Executar.")

	folders := container.NewVBox(
		widget.NewLabelWithStyle("Pastas", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		formRow("Origem:", s.sourceEntry, "Procurar...", s.onBrowseSource),
		formRow("Destino:", s.destEntry, "Procurar...", s.onBrowseDest),
	)

	options := container.NewVBox(
		widget.NewLabelWithStyle("Opções", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		s.dedupCheck,
		s.sameNameCheck,
		container.NewHBox(widget.NewLabel("Duplicados:"), s.deleteMode),
		s.unknownCheck,
		s.extCheck,
		container.NewHBox(s.emptyCheck, s.leftoverCheck),
		s.depCheck,
	)

	buttons := container.NewHBox(
		s.analyzeButton, s.executeButton, s.cancelButton, layout.NewSpacer())

	// aba de pré-visualização: filtro + cabeçalho + tabela
	header := container.NewGridWithColumns(4,
		widget.NewLabelWithStyle("Arquivo", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Ação", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Destino", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Tamanho", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)
	s.table = widget.NewTable(
		func() (int, int) { return len(s.tableRows), 4 },
		func() fyne.CanvasObject { return widget.NewLabel("......") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)
			if id.Row >= len(s.tableRows) {
				label.SetText("")
				return
			}
			op := s.tableRows[id.Row]
			switch id.Col {
			case 0:
				label.SetText(op.Source)
			case 1:
				label.SetText(op.Kind.String())
			case 2:
				if op.Destination != "" {
					label.SetText(op.Destination)
				} else {
					label.SetText("—")
				}
			case 3:
				if op.Size > 0 {
					label.SetText(core.HumanSize(op.Size))
				} else {
					label.SetText("")
				}
			}
		},
	)
	s.table.SetColumnWidth(0, 320)
	s.table.SetColumnWidth(1, 150)
	s.table.SetColumnWidth(2, 320)
	s.table.SetColumnWidth(3, 90)

	filterRow := container.NewHBox(widget.NewLabel("Filtrar:"), s.filterSelect, layout.NewSpacer())
	preview := container.NewBorder(container.NewVBox(filterRow, header), nil, nil, nil, s.table)

	tabs := container.NewAppTabs(
		container.NewTabItem("Pré-visualização", preview),
		container.NewTabItem("Log", container.NewBorder(nil, nil, nil, nil, s.logText)),
	)

	top := container.NewVBox(title, subtitle, folders, options, buttons, s.summary)
	bottom := container.NewVBox(s.progress, s.status)
	return container.NewBorder(top, bottom, nil, nil, tabs)
}

// formRow monta uma linha rótulo + campo + botão.
func formRow(label string, entry *widget.Entry, btnLabel string, onTap func()) fyne.CanvasObject {
	btn := widget.NewButton(btnLabel, onTap)
	return container.NewBorder(nil, nil, widget.NewLabel(label), btn, entry)
}

func filterOptions() []string {
	opts := []string{"Todas as operações"}
	for _, k := range []core.OpKind{core.Move, core.MoveToOthers, core.TrashDuplicate,
		core.DeleteDuplicate, core.RemoveDepDir, core.DeleteEmptyDir} {
		opts = append(opts, k.String())
	}
	return opts
}

// ------------------------------------------------------------------ //
// Ações                                                              //
// ------------------------------------------------------------------ //

func (s *mainWindow) onBrowseSource() {
	dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
		if err == nil && uri != nil {
			s.sourceEntry.SetText(uri.Path())
		}
	}, s.window)
}

func (s *mainWindow) onBrowseDest() {
	dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
		if err == nil && uri != nil {
			s.destEntry.SetText(uri.Path())
		}
	}, s.window)
}

// onWindowDrop roteia uma pasta arrastada para o campo (Origem/Destino) sobre
// o qual o usuário soltou.
func (s *mainWindow) onWindowDrop(pos fyne.Position, uris []fyne.URI) {
	if len(uris) == 0 {
		return
	}
	path := uris[0].Path()
	driver := fyne.CurrentApp().Driver()
	if driver == nil {
		s.sourceEntry.SetText(path)
		return
	}
	if contains(driver.AbsolutePositionForObject(s.sourceEntry), s.sourceEntry.Size(), pos) {
		s.sourceEntry.SetText(path)
		return
	}
	if contains(driver.AbsolutePositionForObject(s.destEntry), s.destEntry.Size(), pos) {
		s.destEntry.SetText(path)
		return
	}
	s.sourceEntry.SetText(path) // padrão: origem
}

func contains(p fyne.Position, size fyne.Size, pos fyne.Position) bool {
	return pos.X >= p.X && pos.X <= p.X+size.Width &&
		pos.Y >= p.Y && pos.Y <= p.Y+size.Height
}

func (s *mainWindow) options() core.OrganizeOptions {
	opts := core.DefaultOptions()
	opts.Deduplicate = s.dedupCheck.Checked
	opts.SameNameOnly = s.sameNameCheck.Checked
	opts.PermanentDelete = s.deleteMode.Selected == "Excluir duplicados permanentemente"
	opts.MoveUnknownToOthers = s.unknownCheck.Checked
	opts.ExtensionSubfolders = s.extCheck.Checked
	opts.RemoveEmptyDirs = s.emptyCheck.Checked
	opts.MoveLeftoverDirs = s.leftoverCheck.Checked
	opts.CleanDependencyDirs = s.depCheck.Checked
	return opts
}

func (s *mainWindow) onAnalyze() {
	if s.busy {
		return
	}
	source := strings.TrimSpace(s.sourceEntry.Text)
	dest := strings.TrimSpace(s.destEntry.Text)
	if source == "" || dest == "" {
		dialog.ShowInformation("Pastas", "Informe as pastas de origem e destino.", s.window)
		return
	}
	s.prefs.SetString("source", source)
	s.prefs.SetString("destination", dest)
	opts := s.options()

	s.plan = nil
	s.organizer = nil
	s.executeButton.Disable()
	s.refreshTable()
	s.setBusy(true)
	s.appendLog("Analisando " + source + " → " + dest)

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go func() {
		org, err := core.NewOrganizer(source, dest, opts, func(done, total int, msg string) {
			fyne.Do(func() { s.updateProgress(done, total, msg) })
		})
		if err != nil {
			fyne.Do(func() {
				s.setBusy(false)
				s.appendLog("erro: " + err.Error())
				dialog.ShowError(err, s.window)
			})
			return
		}
		plan, aerr := org.Analyze(ctx)
		fyne.Do(func() {
			s.cancel = nil
			if aerr != nil {
				s.setBusy(false)
				if ctx.Err() != nil {
					s.appendLog("Análise cancelada.")
					s.status.SetText("Análise cancelada.")
				} else {
					s.appendLog("erro: " + aerr.Error())
					dialog.ShowError(aerr, s.window)
				}
				return
			}
			s.organizer = org
			s.plan = &plan
			s.summary.SetText(fmt.Sprintf(
				"%d arquivos • %d movimentos • %d duplicados (%s) • %d operações",
				plan.FilesFound, plan.Moves(), plan.Duplicates,
				core.HumanSize(plan.BytesReclaimable), len(plan.Operations)))
			s.refreshTable()
			s.executeButton.Enable()
			s.setBusy(false)
			s.status.SetText("Análise concluída. Revise a pré-visualização.")
			s.appendLog(fmt.Sprintf("Análise concluída: %d operações (%d duplicados).",
				len(plan.Operations), plan.Duplicates))
		})
	}()
}

func (s *mainWindow) onExecute() {
	if s.busy || s.organizer == nil || s.plan == nil {
		return
	}
	opts := s.options()
	if opts.PermanentDelete && s.plan.Duplicates > 0 {
		confirm := dialog.NewConfirm("Exclusão permanente",
			fmt.Sprintf("%d arquivo(s) serão excluídos PERMANENTEMENTE (sem lixeira). Continuar?",
				s.plan.Duplicates),
			func(ok bool) {
				if ok {
					s.runExecute(opts)
				}
			}, s.window)
		confirm.SetConfirmText("Excluir")
		confirm.Show()
		return
	}
	s.runExecute(opts)
}

func (s *mainWindow) runExecute(opts core.OrganizeOptions) {
	s.executeButton.Disable()
	s.setBusy(true)
	s.appendLog(fmt.Sprintf("Executando %d operações...", len(s.plan.Operations)))

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	plan := s.plan
	org := s.organizer
	go func() {
		report := org.Execute(ctx, plan)
		fyne.Do(func() {
			s.cancel = nil
			s.setBusy(false)
			msg := fmt.Sprintf("Operações concluídas: %d ok, %d falha(s).", report.Succeeded, report.Failed)
			if report.Cancelled {
				msg = fmt.Sprintf("Cancelado pelo usuário. Parcial: %d ok, %d falha(s).",
					report.Succeeded, report.Failed)
			}
			s.appendLog(msg)
			s.status.SetText(msg)
			if len(report.Failures) > 0 {
				detail := strings.Join(report.Failures, "\n")
				s.appendLog("Falhas:\n" + detail)
				dialog.ShowInformation("Atenção", msg+"\n\n"+detail, s.window)
			} else {
				dialog.ShowInformation("Concluído", msg, s.window)
			}
			s.plan = nil
			s.organizer = nil
			s.executeButton.Disable()
			s.refreshTable()
			s.summary.SetText("Selecione as pastas e clique em Analisar.")
		})
	}()
}

func (s *mainWindow) onCancel() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
		s.status.SetText("Cancelando...")
		s.cancelButton.Disable()
	}
}

// ------------------------------------------------------------------ //
// Estado e helpers                                                   //
// ------------------------------------------------------------------ //

func (s *mainWindow) setBusy(busy bool) {
	s.busy = busy
	s.analyzeButton.Disable()
	s.cancelButton.Disable()
	if busy {
		s.cancelButton.Enable()
	}
	s.progress.SetValue(0)
}

func (s *mainWindow) updateProgress(done, total int, msg string) {
	if total > 0 {
		s.progress.SetValue(float64(done) / float64(total))
	}
	s.status.SetText(msg)
}

func (s *mainWindow) refreshTable() {
	var rows []core.Operation
	if s.plan != nil {
		label := s.filterSelect.Selected
		for _, op := range s.plan.Operations {
			if label == "" || label == "Todas as operações" || op.Kind.String() == label {
				rows = append(rows, op)
			}
		}
	}
	if len(rows) > maxPreviewRows {
		rows = rows[:maxPreviewRows]
	}
	s.tableRows = rows
	if s.table != nil {
		s.table.Refresh()
	}
}

func (s *mainWindow) appendLog(msg string) {
	s.logText.SetText(s.logText.Text + msg + "\n")
}

func (s *mainWindow) restorePrefs() {
	s.sourceEntry.SetText(s.prefs.StringWithFallback("source", ""))
	s.destEntry.SetText(s.prefs.StringWithFallback("destination", ""))
}
