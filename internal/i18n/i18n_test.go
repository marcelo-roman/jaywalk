package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestEveryLanguageHasEveryWord(t *testing.T) {
	en, pt := reflect.ValueOf(english), reflect.ValueOf(portuguese)
	for i := range en.NumField() {
		name := en.Type().Field(i).Name
		a, b := en.Field(i).String(), pt.Field(i).String()
		if a == "" || b == "" {
			t.Errorf("%s is missing: en=%q pt=%q", name, a, b)
		}
		for _, verb := range []string{"%s", "%d"} {
			if strings.Count(a, verb) != strings.Count(b, verb) {
				t.Errorf("%s does not take the same values: en=%q pt=%q", name, a, b)
			}
		}
	}
}

func TestForPicksTheLanguage(t *testing.T) {
	for tag, want := range map[string]*Words{"pt-BR": &portuguese, "pt_BR.UTF-8": &portuguese, "PT": &portuguese, "en-US": &english, "de-DE": &english, "": &english} {
		if For(tag) != want {
			t.Errorf("wrong language for %q", tag)
		}
	}
}
