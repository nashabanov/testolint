package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/nashabanov/testolint/internal/registry"
)

func TestRegistry(t *testing.T) {
	registered := make(map[registry.ID]bool)
	names := make(map[string]bool)
	checkers := make(map[uintptr]bool)
	for _, registration := range registrations {
		count := 0
		for _, checker := range []any{registration.suite, registration.configured, registration.parallel, registration.afterParallel, registration.run, registration.packageCheck} {
			value := reflect.ValueOf(checker)
			if value.IsNil() {
				continue
			}
			count++
			pointer := value.Pointer()
			if checkers[pointer] {
				t.Error("checker registered twice")
			}
			checkers[pointer] = true
		}
		if count != 1 || len(registration.ids) == 0 {
			t.Errorf("invalid checker registration: %+v", registration)
		}
		for _, id := range registration.ids {
			if registered[id] {
				t.Errorf("duplicate registration: %s", id)
			}
			registered[id] = true
			if _, ok := registry.Lookup(id); !ok {
				t.Errorf("missing metadata: %s", id)
			}
		}
	}
	catalog, err := os.ReadFile("../../docs/rules.md")
	if err != nil {
		t.Fatal(err)
	}
	documented := make(map[registry.ID]bool)
	for _, match := range regexp.MustCompile("(?m)^\\| <a id=\"testo[0-9]+\"></a>\\[`([A-Z]+[0-9]+)`\\]").FindAllSubmatch(catalog, -1) {
		documented[registry.ID(match[1])] = true
	}
	for id, meta := range registry.All() {
		if !registered[id] {
			t.Errorf("unregistered rule: %s", id)
		}
		defaultState := "disabled"
		if meta.EnableByDefault {
			defaultState = "enabled"
		}
		row := fmt.Sprintf("| <a id=\"%s\"></a>[`%s`](rules/%s.md) | `%s` | %s | %s |", strings.ToLower(string(id)), id, id, meta.Name, meta.Class, defaultState)
		if !strings.Contains(string(catalog), row) {
			t.Errorf("documentation metadata differs from registry: %s", id)
		}
		page, err := os.ReadFile("../../docs/rules/" + string(id) + ".md")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(page), "Violation") || !strings.Contains(string(page), "Valid") {
			t.Errorf("missing examples: %s", id)
		}
		if !strings.Contains(string(catalog), "rules/"+string(id)+".md") {
			t.Errorf("missing index link: %s", id)
		}
		if !documented[id] {
			t.Errorf("undocumented rule: %s", id)
		}
		delete(documented, id)
		if meta.Name == "" || names[meta.Name] {
			t.Errorf("empty or duplicate name: %s", id)
		}
		names[meta.Name] = true
		if meta.Class != registry.Correctness && meta.Class != registry.Policy && meta.Class != registry.Style {
			t.Errorf("invalid class: %s", id)
		}
		if meta.EnableByDefault != (id != "TESTO025" && id != "TESTO026" && id != "TESTO028" && id != "TESTO029" && id != "TESTO031" && id != "TESTO030" && id != "TESTO032") {
			t.Errorf("unexpected default enablement: %s", id)
		}
		if meta.DocURL != "https://github.com/nashabanov/testolint/blob/main/docs/rules/"+string(id)+".md" {
			t.Errorf("invalid documentation URL: %s", id)
		}
	}
	for id := range documented {
		t.Errorf("documented rule missing metadata: %s", id)
	}
	// Keep every existing diagnostic covered without depending on map iteration order.
	for i := 1; i <= 24; i++ {
		if !registered[registry.ID(fmt.Sprintf("TESTO%03d", i))] {
			t.Errorf("missing existing rule %d", i)
		}
	}
	files, err := filepath.Glob("*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	emitted := make(map[registry.ID]bool)
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range regexp.MustCompile(`"TESTO[0-9]{3}"`).FindAll(source, -1) {
			emitted[registry.ID(strings.Trim(string(id), "\""))] = true
		}
	}
	for id := range emitted {
		if !registered[id] {
			t.Errorf("emitted diagnostic missing registration: %s", id)
		}
	}
	for id := range registered {
		if !emitted[id] {
			t.Errorf("registered diagnostic has no implementation: %s", id)
		}
	}
}

// Published navigation entry points must continue to reach the per-rule pages.
func TestDocumentationLinks(t *testing.T) {
	files, err := filepath.Glob("../../docs/rules/*.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != registry.Len() {
		t.Fatalf("rule pages=%d, registry=%d", len(files), registry.Len())
	}
	guides, err := filepath.Glob("../../docs/*.md")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, guides...)
	files = append(files, "../../README.md", "../../CONTRIBUTING.md")
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		prose := regexp.MustCompile("(?s)```.*?```|`[^`]*`").ReplaceAllString(string(source), "")
		for _, match := range regexp.MustCompile(`\[[^\]]*\]\(([^)]+)\)`).FindAllStringSubmatch(prose, -1) {
			link, _, _ := strings.Cut(match[1], "#")
			if link == "" || strings.Contains(link, "://") {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(file), link)); err != nil {
				t.Errorf("%s: broken link %s: %v", file, link, err)
			}
		}
	}
}
