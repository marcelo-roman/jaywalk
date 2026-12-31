package history

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/share"
)

func received(paths ...string) share.Transfer {
	return share.Transfer{From: "study", To: "media", Incoming: true, Paths: paths, Size: 5, Ended: time.Now()}
}

func write(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTheFilesAreStillListedAfterARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new folder", "files.json")
	first, second, folder := write(t, "a.txt"), write(t, "b.txt"), t.TempDir()
	l := Open(path)
	if err := l.Add(received(first)); err != nil {
		t.Fatal(err)
	}
	sent := share.Transfer{From: "media", To: "office", Paths: []string{second, folder}, Ended: time.Now()}
	if err := l.Add(sent); err != nil {
		t.Fatal(err)
	}
	got := Open(path).Files()
	if len(got) != 3 || !got[0].Folder || got[0].With != "office" || got[1].Name() != "b.txt" || got[1].Size != 5 || got[1].Incoming {
		t.Fatalf("got %+v", got)
	}
	if got[2].Name() != "a.txt" || got[2].With != "study" || !got[2].Incoming {
		t.Errorf("got %+v", got[2])
	}
	if got[0].ID <= got[1].ID || got[1].ID <= got[2].ID {
		t.Error("two files have the same id")
	}
}

func TestOnlyFilesThatArrivedAreListed(t *testing.T) {
	l := Open(filepath.Join(t.TempDir(), "files.json"))
	failed, pasted := received(write(t, "a.txt")), received(write(t, "b.txt"))
	failed.Err, pasted.Paste = errors.New("no space"), true
	for _, transfer := range []share.Transfer{failed, pasted, received()} {
		if err := l.Add(transfer); err != nil || len(l.Files()) != 0 {
			t.Errorf("got %+v, %v", l.Files(), err)
		}
	}
}

func TestAFileThatWasDeletedIsMarked(t *testing.T) {
	l := Open(filepath.Join(t.TempDir(), "files.json"))
	kept, deleted := write(t, "a.txt"), write(t, "b.txt")
	if err := l.Add(received(kept, deleted)); err != nil {
		t.Fatal(err)
	}
	before := l.Files()
	os.Remove(deleted)
	l.Check()
	if got := l.Files(); !got[0].Gone || got[1].Gone || before[0].Gone {
		t.Errorf("got %+v, before %+v", got, before)
	}
}

func TestTheListHasALimitAndCanBeCleared(t *testing.T) {
	path := filepath.Join(t.TempDir(), "files.json")
	l, file := Open(path), write(t, "a.txt")
	for range most/50 + 1 {
		many := make([]string, 50)
		for i := range many {
			many[i] = file
		}
		if err := l.Add(received(many...)); err != nil {
			t.Fatal(err)
		}
	}
	if len(l.Files()) != most {
		t.Errorf("%d files", len(l.Files()))
	}
	if err := l.Clear(); err != nil || len(l.Files()) != 0 || len(Open(path).Files()) != 0 {
		t.Errorf("the list is not empty: %v", err)
	}
	if _, err := os.Stat(file); err != nil {
		t.Error("the file was deleted with the list")
	}
	if err := l.Clear(); err != nil {
		t.Error(err)
	}
}

func TestAListThatCannotBeReadStartsAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "files.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if l := Open(path); len(l.Files()) != 0 || l.Add(received(write(t, "a.txt"))) != nil {
		t.Error("the list does not start again")
	}
}
