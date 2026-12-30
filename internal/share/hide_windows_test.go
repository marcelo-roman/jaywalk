package share

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func hidden(t *testing.T, path string) bool {
	t.Helper()
	a, err := windows.GetFileAttributes(windows.StringToUTF16Ptr(path))
	if err != nil {
		t.Fatal(err)
	}
	return a&windows.FILE_ATTRIBUTE_HIDDEN != 0
}

func TestAFileThatLeavesAHiddenFolderIsSeen(t *testing.T) {
	folder := t.TempDir()
	staging := filepath.Join(folder, ".jaywalk-test")
	if err := os.Mkdir(staging, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := hide(staging); err != nil {
		t.Fatal(err)
	}
	if !hidden(t, staging) {
		t.Fatal("the folder is still seen")
	}
	if err := os.WriteFile(filepath.Join(staging, "a.txt"), []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	to := filepath.Join(folder, "a.txt")
	if err := os.Rename(filepath.Join(staging, "a.txt"), to); err != nil {
		t.Fatal(err)
	}
	if hidden(t, to) {
		t.Fatal("the file came out hidden")
	}
}
