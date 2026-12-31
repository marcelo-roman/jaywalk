package main

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/history"
	"github.com/marcelo-roman/jaywalk/internal/update"
)

func TestAMachineWithoutSettingsWaitsToBeAdded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jaywalk.yaml")
	ctx, cancel := context.WithCancel(context.Background())
	a := &app{path: path, files: history.Open(filesList(path)), ctx: ctx, log: slog.New(slog.NewTextHandler(io.Discard, nil)), stats: newRecorder(), updates: update.New(update.Options{})}
	a.restart()
	defer func() {
		cancel()
		<-a.ended
	}()
	for range 100 {
		if s := a.Status(); s.Unpaired {
			if _, err := os.Stat(path); err == nil {
				t.Error("waiting wrote the settings")
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	if got := a.Status().Link; got == gui.NotRunning {
		t.Error("the program stopped because there are no settings yet")
	} else {
		t.Errorf("the link is %v", got)
	}
}
