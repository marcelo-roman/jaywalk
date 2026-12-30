package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestEveryLanguageHasEveryWord(t *testing.T) {
	en := reflect.ValueOf(english)
	for tag, words := range map[string]Words{"pt": portuguese, "es": spanish} {
		other := reflect.ValueOf(words)
		for i := range en.NumField() {
			name := en.Type().Field(i).Name
			a, b := en.Field(i).String(), other.Field(i).String()
			if a == "" || b == "" {
				t.Errorf("%s is missing: en=%q %s=%q", name, a, tag, b)
			}
			for _, verb := range []string{"%s", "%d"} {
				if strings.Count(a, verb) != strings.Count(b, verb) {
					t.Errorf("%s does not take the same values: en=%q %s=%q", name, a, tag, b)
				}
			}
		}
	}
}

func TestForPicksTheLanguage(t *testing.T) {
	for tag, want := range map[string]*Words{
		"pt-BR": &portuguese, "pt_BR.UTF-8": &portuguese, "PT": &portuguese,
		"es-MX": &spanish, "en-US": &english, "de-DE": &english, "": &english,
	} {
		if For(tag) != want {
			t.Errorf("wrong language for %q", tag)
		}
	}
}

func TestTheChosenLanguageWins(t *testing.T) {
	defer Use("")
	if Use("es"); Current() != &spanish {
		t.Error("the choice was not respected")
	}
	if Use(""); Current() != For(systemLanguage()) {
		t.Error("without a choice, the one of the system is used")
	}
}
