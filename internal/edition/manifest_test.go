package edition

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type manifest struct {
	Languages []struct {
		Tag string `xml:"Language,attr"`
	} `xml:"Resources>Resource"`
	Extensions []struct {
		Category   string `xml:"Category,attr"`
		Parameters string `xml:"Parameters,attr"`
		Task       struct {
			ID      string `xml:"TaskId,attr"`
			Enabled string `xml:"Enabled,attr"`
		} `xml:"StartupTask"`
	} `xml:"Applications>Application>Extensions>Extension"`
	Capabilities []struct {
		Name string `xml:"Name,attr"`
	} `xml:"Capabilities>Capability"`
}

func readManifest(t *testing.T) (folder string, m manifest) {
	t.Helper()
	folder = filepath.Join("..", "..", "installer", "msix")
	body, err := os.ReadFile(filepath.Join(folder, "AppxManifest.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	return folder, m
}

func TestThePackageStartsWithWindowsOnlyWhenAsked(t *testing.T) {
	_, m := readManifest(t)
	if len(m.Extensions) != 1 {
		t.Fatalf("%d extensions", len(m.Extensions))
	}
	e := m.Extensions[0]
	if e.Category != "windows.startupTask" || e.Task.ID != TaskID || e.Task.Enabled != "false" || e.Parameters != "-background" {
		t.Errorf("the task is %+v", e)
	}
}

func TestThePackageAsksOnlyForWhatEveryDesktopProgramNeeds(t *testing.T) {
	_, m := readManifest(t)
	if len(m.Capabilities) != 1 || m.Capabilities[0].Name != "runFullTrust" {
		t.Errorf("it asks for %v, and each one must be justified to the Store", m.Capabilities)
	}
}

func TestEveryLanguageOfThePackageHasItsDescription(t *testing.T) {
	folder, m := readManifest(t)
	var tags, said []string
	for _, l := range m.Languages {
		tags = append(tags, l.Tag)
		body, err := os.ReadFile(filepath.Join(folder, "Strings", l.Tag, "Resources.resw"))
		if err != nil {
			t.Fatal(err)
		}
		_, text, _ := strings.Cut(string(body), `name="Description"`)
		if text == "" || slices.Contains(said, text) {
			t.Errorf("%s has no description of its own", l.Tag)
		}
		said = append(said, text)
	}
	if !slices.Equal(tags, []string{"en", "pt-BR", "es"}) {
		t.Errorf("the languages are %v", tags)
	}
}
