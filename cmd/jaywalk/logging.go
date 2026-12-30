package main

import (
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
)

const largestLog = 4 << 20

type rolling struct {
	mu   sync.Mutex
	path string
	most int64
	file *os.File
	size int64
}

func roll(path string, most int64) (*rolling, error) {
	r := &rolling{path: path, most: most}
	if err := r.open(); err != nil {
		return nil, err
	}
	if r.size >= most {
		r.turn()
	}
	return r, nil
}

func (r *rolling) open() error {
	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	r.file, r.size = f, 0
	if info, err := f.Stat(); err == nil {
		r.size = info.Size()
		if !info.Mode().IsRegular() {
			r.most = math.MaxInt64
		}
	}
	debug.SetCrashOutput(f, debug.CrashOptions{})
	return nil
}

func (r *rolling) turn() {
	debug.SetCrashOutput(nil, debug.CrashOptions{})
	r.file.Close()
	os.Rename(r.path, r.path+".1")
	if err := r.open(); err != nil {
		r.file = nil
		return
	}
	r.size = 0
}

func (r *rolling) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file != nil && r.size+int64(len(p)) > r.most {
		r.turn()
	}
	if r.file == nil {
		return len(p), nil
	}
	n, err := r.file.Write(p)
	r.size += int64(n)
	return n, err
}

func (r *rolling) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file != nil {
		debug.SetCrashOutput(nil, debug.CrashOptions{})
		r.file.Close()
		r.file = nil
	}
}

func newLogger(verbose bool, path string) (*slog.Logger, func(), error) {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	var w io.Writer = os.Stderr
	closeLog := func() {}
	if path == os.DevNull {
		w, path = io.Discard, ""
	}
	if path != "" {
		if dir := filepath.Dir(path); dir != "" {
			os.MkdirAll(dir, 0o700)
		}
		r, err := roll(path, largestLog)
		if err != nil {
			return nil, nil, fmt.Errorf("cannot write the log: %w", err)
		}
		w, closeLog = r, r.Close
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})), closeLog, nil
}
