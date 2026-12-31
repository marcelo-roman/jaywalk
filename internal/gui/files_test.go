package gui

import (
	"fmt"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/history"
)

func shared(v *view) *view {
	names := []string{"budget.xlsx", "a very long name of a file that does not fit in one line of the window at all, not even close.png", "setup.exe", "photos", "talk.mp4", "song.mp3", "site.zip"}
	for i := range 40 {
		f := history.File{ID: int64(1000 - i), At: time.Now().Add(-time.Duration(i) * 7 * time.Hour), Path: "/home/user/" + names[i%len(names)], With: "notebook", Incoming: i%3 != 1, Size: int64(i+1) * 734_003}
		f.Folder, f.Gone = i%len(names) == 3, i%5 == 4
		v.status.Files = append(v.status.Files, f)
	}
	v.page = filesPage
	return v
}

func TestTheFilesAreListedWithTheirActions(t *testing.T) {
	t.Parallel()
	v := drawn(shared(serverView("en", 1)))
	for id, want := range map[string]bool{
		fmt.Sprint(idOpenFile, 1000): true, fmt.Sprint(idShowFile, 1000): true,
		fmt.Sprint(idOpenFile, 997): false, fmt.Sprint(idShowFile, 997): true,
		fmt.Sprint(idOpenFile, 996): false, fmt.Sprint(idShowFile, 996): false,
		idOpenFiles: true, idClearFiles: true,
	} {
		if got := v.find(id) != nil; got != want {
			t.Errorf("%s: got %v", id, got)
		}
	}
	if v.find(fmt.Sprint(idShowFile, 1000-38)) != nil {
		t.Error("the files far below have buttons")
	}
	if f, ok := v.file("997"); !ok || f.Name() != "photos" {
		t.Errorf("got %+v", f)
	}
	if _, ok := v.file("5"); ok {
		t.Error("a file that is not in the list was found")
	}
}

func TestTheFilesAreSeparatedByDirection(t *testing.T) {
	t.Parallel()
	v := shared(serverView("en", 1))
	all := len(v.shelved())
	v.shelf = receivedFiles
	received := len(v.shelved())
	v.shelf = sentFiles
	if sent := len(v.shelved()); all != 40 || sent != 13 || received != 27 {
		t.Errorf("%d files, %d received, %d sent", all, received, sent)
	}
}

func TestAnEmptyListSaysHowToSend(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.page = filesPage
	if drawn(v); v.find(idClearFiles) != nil || v.find(idOpenFiles) == nil {
		t.Errorf("got %+v", v.hots)
	}
}

func TestTheDayOfAFileIsEasyToRead(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	now := time.Date(2027, 3, 1, 0, 30, 0, 0, time.UTC)
	for want, at := range map[string]time.Time{
		"Today 00:10":        now.Add(-20 * time.Minute),
		"Yesterday 23:50":    now.Add(-40 * time.Minute),
		"Feb 27, 2027 10:00": time.Date(2027, 2, 27, 10, 0, 0, 0, time.UTC),
	} {
		if got := v.dayOf(at, now); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
