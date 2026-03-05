package ciinput

import (
	"reflect"
	"testing"

	"gitlab.com/yoni-gofman/monocle/pkg/monorepo"
)

// stubStrategy is a fake monorepo.Strategy for testing.
type stubStrategy struct {
	// projects maps "status/type" -> list of project names
	projects map[string][]string
}

func (s *stubStrategy) GetProjects(status monorepo.ProjectStatus, opts monorepo.Options) ([]string, error) {
	key := string(status) + "/" + opts.TypeHint
	if v, ok := s.projects[key]; ok {
		return v, nil
	}
	return []string{}, nil
}

func newTestResolver() *Resolver {
	return &Resolver{
		Strategy: &stubStrategy{
			projects: map[string][]string{
				"affected/app":   {"app-a", "app-b"},
				"affected/lib":   {"lib-x"},
				"unaffected/app": {"app-c"},
				"unaffected/lib": {"lib-y", "lib-z"},
				"all/app":        {"app-a", "app-b", "app-c"},
				"all/lib":        {"lib-x", "lib-y", "lib-z"},
			},
		},
		Opts: monorepo.Options{Base: "main", Head: "HEAD"},
	}
}

func TestResolveString_Placeholder(t *testing.T) {
	r := newTestResolver()

	tests := []struct {
		placeholder string
		want        []string
	}{
		{"@get(status=affected,type=app)", []string{"app-a", "app-b"}},
		{"@get(status=affected,type=lib)", []string{"lib-x"}},
		{"@get(status=unaffected,type=app)", []string{"app-c"}},
		{"@get(status=unaffected,type=lib)", []string{"lib-y", "lib-z"}},
		{"@get(status=all,type=app)", []string{"app-a", "app-b", "app-c"}},
		{"@get(status=all,type=lib)", []string{"lib-x", "lib-y", "lib-z"}},
	}

	for _, tt := range tests {
		t.Run(tt.placeholder, func(t *testing.T) {
			got, err := r.Resolve(tt.placeholder)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestResolveString_PassThrough(t *testing.T) {
	r := newTestResolver()

	plain := "ci.yml"
	got, err := r.Resolve(plain)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != plain {
		t.Errorf("expected plain string to pass through, got %v", got)
	}
}

func TestResolveMap(t *testing.T) {
	r := newTestResolver()

	// Simulates the parsed structure of one include entry from .gitlab-ci.yml
	input := map[string]interface{}{
		"local": "ci.yml",
		"inputs": map[string]interface{}{
			"liquibase":       true,
			"review":          true,
			"affected_apps":   "@get(status=affected,type=app)",
			"affected_libs":   "@get(status=affected,type=lib)",
			"unaffected_apps": "@get(status=unaffected,type=app)",
			"unaffected_libs": "@get(status=unaffected,type=lib)",
			"all_apps":        "@get(status=all,type=app)",
			"all_libs":        "@get(status=all,type=lib)",
		},
	}

	got, err := r.Resolve(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result, ok := got.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %T", got)
	}

	inputs, ok := result["inputs"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected inputs to be a map, got %T", result["inputs"])
	}

	checks := map[string][]string{
		"affected_apps":   {"app-a", "app-b"},
		"affected_libs":   {"lib-x"},
		"unaffected_apps": {"app-c"},
		"unaffected_libs": {"lib-y", "lib-z"},
		"all_apps":        {"app-a", "app-b", "app-c"},
		"all_libs":        {"lib-x", "lib-y", "lib-z"},
	}

	for key, want := range checks {
		got, ok := inputs[key]
		if !ok {
			t.Errorf("missing key %q in resolved inputs", key)
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("inputs[%q]: got %v, want %v", key, got, want)
		}
	}

	// plain values should be unchanged
	if inputs["liquibase"] != true {
		t.Errorf("expected liquibase=true, got %v", inputs["liquibase"])
	}
}

func TestResolveArray(t *testing.T) {
	r := newTestResolver()

	// Simulates the full include array (list of include entries)
	input := []interface{}{
		map[string]interface{}{
			"local":  "ci.yml",
			"inputs": map[string]interface{}{"affected_apps": "@get(status=affected,type=app)"},
		},
	}

	got, err := r.Resolve(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arr, ok := got.([]interface{})
	if !ok {
		t.Fatalf("expected []interface{}, got %T", got)
	}

	entry, ok := arr[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected map entry, got %T", arr[0])
	}

	inputs := entry["inputs"].(map[string]interface{})
	if !reflect.DeepEqual(inputs["affected_apps"], []string{"app-a", "app-b"}) {
		t.Errorf("unexpected affected_apps: %v", inputs["affected_apps"])
	}
}

// TestOmitEmpty_PerPlaceholder verifies that omitempty=true on a specific
// @get(...) placeholder drops that key when the result is empty, while a
// placeholder without it is always included (even when empty).
func TestOmitEmpty_PerPlaceholder(t *testing.T) {
	r := &Resolver{
		Strategy: &stubStrategy{
			projects: map[string][]string{
				"affected/app": {"app-a"},
				"affected/lib": {}, // empty
			},
		},
		Opts: monorepo.Options{},
		// global default is false — per-placeholder param must drive omit
	}

	input := map[string]interface{}{
		// explicit omitempty=true  → omitted when empty
		"affected_libs": "@get(status=affected,type=lib,omitempty=true)",
		// no omitempty             → always included, even when empty
		"affected_apps": "@get(status=affected,type=app)",
		// plain string             → always included
		"plain": "hello",
	}

	got, err := r.Resolve(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := got.(map[string]interface{})

	if _, ok := result["affected_libs"]; ok {
		t.Error("expected affected_libs to be omitted (omitempty=true, empty result), but it was present")
	}
	if _, ok := result["affected_apps"]; !ok {
		t.Error("expected affected_apps to be present (no omitempty), but it was missing")
	}
	if result["plain"] != "hello" {
		t.Errorf("expected plain=hello, got %v", result["plain"])
	}
}

// TestOmitEmpty_GlobalDefault verifies that OmitEmpty=true on the Resolver
// acts as the default, and omitempty=false on a placeholder opts back out.
func TestOmitEmpty_GlobalDefault(t *testing.T) {
	r := &Resolver{
		Strategy: &stubStrategy{
			projects: map[string][]string{
				"affected/app": {},
				"affected/lib": {},
			},
		},
		Opts:      monorepo.Options{},
		OmitEmpty: true, // global default: omit empty results
	}

	input := map[string]interface{}{
		// follows global default  → omitted when empty
		"affected_apps": "@get(status=affected,type=app)",
		// explicit opt-out        → included even when empty
		"affected_libs": "@get(status=affected,type=lib,omitempty=false)",
	}

	got, err := r.Resolve(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := got.(map[string]interface{})

	if _, ok := result["affected_apps"]; ok {
		t.Error("expected affected_apps to be omitted (global OmitEmpty=true, empty), but it was present")
	}
	if _, ok := result["affected_libs"]; !ok {
		t.Error("expected affected_libs to be present (omitempty=false opt-out), but it was missing")
	}
}
