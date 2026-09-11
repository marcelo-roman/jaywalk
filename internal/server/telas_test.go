package server

import (
	"testing"

	"flit/internal/geom"
)

func TestUmMonitorLevaONomeDaMaquina(t *testing.T) {
	ses := &session{
		name:   "note",
		bounds: geom.Rect{W: 1920, H: 1080},
	}
	telas := telasDe(ses)
	if len(telas) != 1 {
		t.Fatalf("uma maquina de um monitor ofereceu %d telas", len(telas))
	}
	if _, ok := telas["note"]; !ok {
		t.Fatalf("a tela devia levar o nome da maquina, veio %v", telas)
	}
}

func TestCadaMonitorVirouUmaTela(t *testing.T) {
	// Duas telas separadas e o que deixa arrastar so uma delas para o lado do
	// servidor: a outra simplesmente nao faz fronteira.
	ses := &session{
		name:   "note",
		bounds: geom.Rect{X: -1920, W: 3840, H: 2160},
		monitores: []geom.Rect{
			{X: -1920, Y: 442, W: 1920, H: 1080},
			{X: 0, Y: 0, W: 1920, H: 2160},
		},
	}
	telas := telasDe(ses)
	if len(telas) != 2 {
		t.Fatalf("esperava duas telas, veio %v", telas)
	}
	if area, ok := telas["note-1"]; !ok || area.X != -1920 {
		t.Errorf("note-1 = %v", area)
	}
	if area, ok := telas["note-2"]; !ok || area.W != 1920 || area.H != 2160 {
		t.Errorf("note-2 = %v", area)
	}
}
