package gui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestMainWindowBuilds(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	w := ShowMainWindow(a)
	if w == nil {
		t.Fatal("janela não foi criada")
	}
	if got := w.Title(); got != "Organizador de Arquivos" {
		t.Errorf("título da janela = %q", got)
	}
}
