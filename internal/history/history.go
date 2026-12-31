package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/share"
)

const most = 200

type File struct {
	ID       int64     `json:"id"`
	At       time.Time `json:"at"`
	Path     string    `json:"path"`
	With     string    `json:"with"`
	Incoming bool      `json:"incoming,omitempty"`
	Folder   bool      `json:"folder,omitempty"`
	Size     int64     `json:"size,omitempty"`
	Gone     bool      `json:"-"`
}

func (f File) Name() string { return filepath.Base(f.Path) }

type Log struct {
	path  string
	mu    sync.Mutex
	files []File
}

func Open(path string) *Log {
	l := &Log{path: path}
	if b, err := os.ReadFile(path); err == nil && json.Unmarshal(b, &l.files) != nil {
		l.files = nil
	}
	return l
}

func (l *Log) Files() []File {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.files
}

func (l *Log) Add(t share.Transfer) error {
	if t.Err != nil || t.Paste || len(t.Paths) == 0 {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	next := t.Ended.UnixNano()
	if len(l.files) > 0 {
		next = max(next, l.files[0].ID+1)
	}
	files := slices.Clone(l.files)
	for i, path := range t.Paths {
		f := File{ID: next + int64(i), At: t.Ended, Path: path, With: t.To, Incoming: t.Incoming}
		if t.Incoming {
			f.With = t.From
		}
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			f.Folder = true
		} else if err == nil {
			f.Size = info.Size()
		}
		if len(t.Paths) == 1 {
			f.Size = t.Size
		}
		files = slices.Insert(files, 0, f)
	}
	l.files = files[:min(len(files), most)]
	return l.save()
}

func (l *Log) Clear() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.files = nil
	if err := os.Remove(l.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (l *Log) Check() {
	gone := map[string]bool{}
	for _, f := range l.Files() {
		if _, known := gone[f.Path]; !known {
			_, err := os.Stat(f.Path)
			gone[f.Path] = os.IsNotExist(err)
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	files := slices.Clone(l.files)
	for i := range files {
		files[i].Gone = gone[files[i].Path]
	}
	l.files = files
}

func (l *Log) save() error {
	b, err := json.Marshal(l.files)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o700); err != nil {
		return err
	}
	partial := l.path + ".new"
	if err := os.WriteFile(partial, b, 0o600); err != nil {
		return err
	}
	return os.Rename(partial, l.path)
}
