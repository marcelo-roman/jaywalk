package main

import "testing"

func TestEachProgramIsToldOnce(t *testing.T) {
	told := notices{}
	if !told.first("regedit") || told.first("regedit") || !told.first("mmc") {
		t.Error("each program has one notice")
	}
}

func TestWithoutTheHelperTheServerAndTheClientUseTheirOwnInput(t *testing.T) {
	var h helping
	if c, err := h.capture(); c != nil || err != nil {
		t.Errorf("got %v, %v", c, err)
	}
	if in, err := h.injector(); in != nil || err != nil {
		t.Errorf("got %v, %v", in, err)
	}
}
