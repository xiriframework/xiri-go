package schema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	stat, err := os.ReadFile(filepath.Join("..", "golden", "testdata", "stat.json"))
	if err != nil {
		t.Fatal(err)
	}
	bad := `{"type":"stat","data":{"label":"x"}}`
	many := "[" + strings.TrimSuffix(strings.Repeat(bad+",", 30), ",") + "]"

	for _, c := range []struct {
		name, page string
		want       []string // Teilstrings der Meldung; leer = gültig
	}{
		{"gültiges Golden", string(stat), nil},
		{"Seite mit gültigem Golden", "[" + string(stat) + "]", nil},
		{"leere Seite", "[]", nil},
		{"Pflichtfeld fehlt", "[" + bad + "]", []string{"/0/data: ", "value"}},
		{"unbekannter Typ", `{"type":"nope"}`, []string{"/type: ", `"nope"`}},
		{"kein JSON", `{`, []string{"JSON"}},
		{"type fehlt", `{"data":{}}`, []string{"/type: fehlt"}},
		{"falscher Typ eines Felds", `{"type":"stat","data":{"label":"x","value":true}}`, []string{"/data/value: "}},
		{"Kind-Komponente", `[{"type":"stat","data":{"label":"x","value":1}},{"type":"container","data":{"components":[` +
			`{"type":"stat","data":{"label":"x","value":1}},{"type":"stat","data":{"label":"x","value":1,"foo":2}}]}}]`,
			[]string{"/1/data/components/1/data: ", "foo"}},
		{"Nachladen mit fremdem Feld", `{"type":"list","data":{"url":"/x","label":"y"}}`, []string{"/data: "}},
		{"Nachladen mit falschem Typ", `{"type":"list","data":{"url":5}}`, []string{"/data/url: "}},
		{"Nachladen mit falschem reload", `{"type":"list","data":{"url":"/x","reload":"y"}}`, []string{"/data/reload: "}},
		{"stat lädt nicht nach", `{"type":"stat","data":{"url":"/x"}}`, []string{"/data: "}},
		{"type keine Zeichenkette", `{"type":5,"data":{}}`, []string{"/type: unbekannter Typ 5"}},
		{"type null", `{"type":null,"data":{}}`, []string{"/type: unbekannter Typ null"}},
		{"viele Fehler", many, []string{"/19/data", "… und 10 weitere"}},
	} {
		err := Validate([]byte(c.page))
		if c.want == nil {
			if err != nil {
				t.Errorf("%s: unerwarteter Fehler: %v", c.name, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s: Fehler erwartet", c.name)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: Meldung enthält %q nicht:\n%v", c.name, w, err)
			}
		}
	}
}

func TestValidateLimitsLines(t *testing.T) {
	// Nach 20 Verstößen nur noch der Hinweis, kein 21. Verstoß.
	many := "[" + strings.TrimSuffix(strings.Repeat(`{"type":"nope"},`, 30), ",") + "]"
	err := Validate([]byte(many))
	if err == nil {
		t.Fatal("Fehler erwartet")
	}
	if lines := strings.Split(err.Error(), "\n"); len(lines) != 21 {
		t.Errorf("%d Zeilen, erwartet 20 Verstöße + Hinweis:\n%v", len(lines), err)
	}
}
