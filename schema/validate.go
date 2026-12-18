package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/xiriframework/xiri-go/component/core"
)

// maxViolations begrenzt die Meldung, damit sie als Retry-Hinweis für ein LLM kurz bleibt.
const maxViolations = 20

const componentRef = "#/$defs/component"

// Validate prüft eine Komponente (JSON-Objekt) oder eine Seite (Array von Komponenten) gegen das Schema. Jeder
// Verstoß wird zu einer Zeile `<JSON-Pointer>: <Grund>`, etwa `/1/data/value: …`; höchstens 20, danach
// `… und N weitere`. Gedacht für Seiten-JSON, das ein LLM erzeugt: Die Meldung taugt als Hinweis für einen Retry.
func Validate(page []byte) error {
	defs, err := document()
	if err != nil {
		return err
	}
	var v any
	if err := json.Unmarshal(page, &v); err != nil {
		return fmt.Errorf("kein gültiges JSON: %w", err)
	}
	c := &checker{defs: defs}
	if list, ok := v.([]any); ok {
		for i, comp := range list {
			c.component(fmt.Sprintf("/%d", i), comp)
		}
	} else {
		c.component("", v)
	}
	if len(c.violations) > maxViolations {
		rest := len(c.violations) - maxViolations
		c.violations = append(c.violations[:maxViolations], fmt.Sprintf("… und %d weitere", rest))
	}
	if len(c.violations) == 0 {
		return nil
	}
	return errors.New(strings.Join(c.violations, "\n"))
}

var document = sync.OnceValues(func() (map[string]*jsonschema.Schema, error) {
	doc, err := Document()
	if err != nil {
		return nil, err
	}
	return doc.Defs, nil
})

// checker geht Schema und JSON gemeinsam durch, damit jeder Verstoß seine Stelle im JSON kennt. jsonschema-go
// meldet nur Schema-Pfade; es prüft hier je Knoten die Regeln dieser Ebene, die Kinder prüft der checker selbst.
type checker struct {
	defs       map[string]*jsonschema.Schema
	violations []string
}

func (c *checker) add(ptr, msg string) {
	if ptr == "" {
		ptr = "/"
	}
	c.violations = append(c.violations, ptr+": "+msg)
}

func (c *checker) component(ptr string, v any) {
	m, ok := v.(map[string]any)
	if !ok {
		c.add(ptr, fmt.Sprintf("Komponente muss ein Objekt {type, data} sein, ist %s", jsonType(v)))
		return
	}
	raw, ok := m["type"]
	if !ok {
		c.add(ptr+"/type", "fehlt")
		return
	}
	typ, _ := raw.(string)
	if !slices.Contains(core.ComponentTypes(), typ) {
		shown, _ := json.Marshal(raw)
		c.add(ptr+"/type", "unbekannter Typ "+string(shown))
		return
	}
	data, ok := m["data"]
	if !ok {
		c.add(ptr+"/data", "fehlt")
		return
	}
	c.walk(c.data(typ), data, ptr+"/data")
}

// data ist das Schema des data-Felds eines Typs, aus dem Zweig in $defs/component.
func (c *checker) data(typ string) *jsonschema.Schema {
	for _, b := range c.defs["component"].OneOf {
		if *b.Properties["type"].Const == typ {
			return b.Properties["data"]
		}
	}
	return nil
}

func (c *checker) walk(s *jsonschema.Schema, v any, ptr string) {
	if s.Ref == componentRef {
		c.component(ptr, v)
		return
	}
	if s.Ref != "" {
		c.walk(c.defs[strings.TrimPrefix(s.Ref, "#/$defs/")], v, ptr)
		return
	}
	if s.AnyOf != nil {
		c.anyOf(s, v, ptr)
		return
	}
	if err := validateLevel(s, v); err != nil {
		c.add(ptr, err.Error())
		return
	}
	switch v := v.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(v)) {
			if sub, ok := s.Properties[k]; ok {
				c.walk(sub, v[k], ptr+"/"+escape(k))
			} else if s.AdditionalProperties != nil {
				c.walk(s.AdditionalProperties, v[k], ptr+"/"+escape(k))
			}
		}
	case []any:
		if s.Items != nil {
			for i, e := range v {
				c.walk(s.Items, e, fmt.Sprintf("%s/%d", ptr, i))
			}
		}
	}
}

// anyOf: gültig, wenn ein Zweig passt; sonst zählen die Verstöße des Zweigs, der am wenigsten hat, bei Gleichstand
// der, der mehr Keys des JSON kennt (bei data mit SetURL also je nach Inhalt der Lade- oder der Daten-Zweig).
func (c *checker) anyOf(s *jsonschema.Schema, v any, ptr string) {
	var best []string
	bestKnown := -1
	for _, b := range s.AnyOf {
		sub := &checker{defs: c.defs}
		sub.walk(b, v, ptr)
		if len(sub.violations) == 0 {
			return
		}
		known := c.knownKeys(b, v)
		if bestKnown < 0 || len(sub.violations) < len(best) || len(sub.violations) == len(best) && known > bestKnown {
			best, bestKnown = sub.violations, known
		}
	}
	c.violations = append(c.violations, best...)
}

// knownKeys zählt die Keys von v, die das Schema s als Property kennt.
func (c *checker) knownKeys(s *jsonschema.Schema, v any) int {
	if s.Ref != "" && s.Ref != componentRef {
		s = c.defs[strings.TrimPrefix(s.Ref, "#/$defs/")]
	}
	m, _ := v.(map[string]any)
	n := 0
	for k := range m {
		if _, ok := s.Properties[k]; ok {
			n++
		}
	}
	return n
}

var levels sync.Map // *jsonschema.Schema → *jsonschema.Resolved

// validateLevel prüft v gegen die Regeln von s ohne die Kinder: Properties, Items und AdditionalProperties werden
// zu true (beliebig), nur additionalProperties: false bleibt, damit fremde Keys auffallen.
func validateLevel(s *jsonschema.Schema, v any) error {
	r, ok := levels.Load(s)
	if !ok {
		flat := *s
		if s.Properties != nil {
			flat.Properties = map[string]*jsonschema.Schema{}
			for k := range s.Properties {
				flat.Properties[k] = &jsonschema.Schema{}
			}
		}
		if s.Items != nil {
			flat.Items = &jsonschema.Schema{}
		}
		if s.AdditionalProperties != nil && s.AdditionalProperties.Not == nil {
			flat.AdditionalProperties = &jsonschema.Schema{}
		}
		resolved, err := flat.Resolve(nil)
		if err != nil {
			return err
		}
		r, _ = levels.LoadOrStore(s, resolved)
	}
	if err := r.(*jsonschema.Resolved).Validate(v); err != nil {
		return errors.New(validating.ReplaceAllString(err.Error(), ""))
	}
	return nil
}

// validating entfernt die Schema-Pfade, die jsonschema-go jeder Meldung voranstellt.
var validating = regexp.MustCompile(`validating [^:]*: `)

func escape(key string) string {
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(key)
}

func jsonType(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case []any:
		return "ein Array"
	case string:
		return "ein String"
	case float64:
		return "eine Zahl"
	case bool:
		return "ein Boolean"
	}
	return fmt.Sprintf("%T", v)
}
