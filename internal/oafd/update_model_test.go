package oafd

import (
	"strings"
	"testing"
)

// A deployment's context and memory share change by plan; 0 restores the
// profile's context.
func TestUpdateModel(t *testing.T) {
	f := newFixture(t)
	code, plan := f.do(t, "PUT", "/api/v1/models/does-not-exist", map[string]any{"max_model_len": 4096}, token)
	if code != 404 {
		t.Fatalf("unknown model: %d %v", code, plan)
	}
	_, list := f.do(t, "GET", "/api/v1/models", nil, token)
	models, _ := list["models"].([]any)
	if len(models) == 0 {
		t.Fatal("fixture has no models")
	}
	name := models[0].(map[string]any)["name"].(string)
	if c, _ := f.do(t, "PUT", "/api/v1/models/"+name, map[string]any{}, token); c != 400 {
		t.Fatalf("empty change: %d", c)
	}
	code, plan = f.do(t, "PUT", "/api/v1/models/"+name, map[string]any{"max_model_len": 4096}, token)
	if code/100 != 2 || !strings.Contains(plan["diff"].(string), "maxModelLen: 4096") {
		t.Fatalf("plan: %d %v", code, plan)
	}
}

// The models list says what context each model is served with and what its
// profile would give it, so a console can show and reset it.
func TestModelContextView(t *testing.T) {
	f := newFixture(t)
	_, list := f.do(t, "GET", "/api/v1/models", nil, token)
	seen := 0
	for _, x := range list["models"].([]any) {
		m := x.(map[string]any)
		win, _ := m["context_window"].(float64)
		def, _ := m["context_default"].(float64)
		own, _ := m["max_model_len"].(float64)
		if win == 0 && def == 0 {
			continue // an engine that sets its own context
		}
		seen++
		if want := own; want == 0 && win != def || want != 0 && win != want {
			t.Errorf("%s: context_window %v, max_model_len %v, context_default %v", m["name"], win, own, def)
		}
	}
	if seen == 0 {
		t.Fatalf("no model reports its context: %v", list)
	}
}
