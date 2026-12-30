package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheLogDoesNotGrowForever(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jaywalk.log")
	r, err := roll(path, 1000)
	if err != nil {
		t.Fatal(err)
	}
	line := []byte(strings.Repeat("x", 99) + "\n")
	for range 35 {
		if _, err := r.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	r.Close()
	now, _ := os.Stat(path)
	before, err := os.Stat(path + ".1")
	if err != nil || now.Size() > 1000 || before.Size() > 1000 || now.Size() == 0 {
		t.Fatalf("the log has %d bytes and the one before %v: %v", now.Size(), before, err)
	}
	if left, _ := os.ReadDir(filepath.Dir(path)); len(left) != 2 {
		t.Errorf("%d files were left", len(left))
	}

	if err := os.WriteFile(path, make([]byte, 5000), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err = roll(path, 1000)
	if err != nil {
		t.Fatal(err)
	}
	r.Write(line)
	r.Close()
	now, _ = os.Stat(path)
	before, _ = os.Stat(path + ".1")
	if now.Size() != 100 || before.Size() != 5000 {
		t.Errorf("a log that was already long: %d bytes now, %d before", now.Size(), before.Size())
	}
}

func TestNothingIsRenamedWhenTheLogIsNotAFile(t *testing.T) {
	log, done, err := newLogger(false, os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	log.Info("nowhere")
	if _, err := os.Stat(os.DevNull + ".1"); err == nil {
		t.Error("the place where nothing is kept was renamed")
	}
}
