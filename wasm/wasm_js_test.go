//go:build js && wasm

package wasm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"syscall/js"
	"testing"

	"github.com/breskos/gopher-learn/model"
)

// These tests run in WebAssembly (in Node.js) and check the bridge to
// JavaScript; convert_test.go checks the rest on every platform.

func unwrap(t *testing.T, r js.Value) js.Value {
	t.Helper()
	if e := r.Get("error"); !e.IsUndefined() {
		t.Fatalf("error: %s", e.String())
	}
	return r.Get("value")
}

func predictVia(t *testing.T, m js.Value, r model.Record) model.Prediction {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	e := decode[model.Prediction](t, m.Call("predict", string(b)).String())
	if e.Error != "" {
		t.Fatal(e.Error)
	}
	return e.Value
}

// TestModule checks that the module predicts every golden record as native
// Go did, with the model loaded as text and as bytes.
func TestModule(t *testing.T) {
	Expose()
	gl := js.Global().Get(Global)
	for _, g := range goldenModels {
		t.Run(g.name, func(t *testing.T) {
			_, want := readGolden(t, g.name)
			saved, err := os.ReadFile(filepath.Join("testdata", g.name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			bytes := js.Global().Get("Uint8Array").New(len(saved))
			js.CopyBytesToJS(bytes, saved)
			for _, arg := range []any{string(saved), bytes} {
				m := unwrap(t, gl.Call("load", arg))
				for i, r := range want.Records {
					samePrediction(t, i, predictVia(t, m, r), want.Predictions[i])
				}
				if got := m.Get("target").String(); got != g.config.Target {
					t.Errorf("target %q", got)
				}
			}
		})
	}
	for _, args := range [][]any{{}, {42}, {"{not json"}} {
		if gl.Call("load", args...).Get("error").IsUndefined() {
			t.Errorf("load%v: no error", args)
		}
	}
	m := unwrap(t, gl.Call("load", js.ValueOf(mustRead(t, "linear-regression.json"))))
	if e := decode[any](t, m.Call("predict").String()); e.Error == "" {
		t.Error("predict(): no error")
	}
}

func TestExposeModel(t *testing.T) {
	m, want := readGolden(t, "linear-regression")
	ExposeModel(m)
	raw := js.Global().Get(Global).Get("model")
	if raw.IsUndefined() {
		t.Fatal("no model")
	}
	if got := raw.Get("task").String(); got != "regression" {
		t.Errorf("task %q", got)
	}
	samePrediction(t, 0, predictVia(t, raw, want.Records[0]), want.Predictions[0])
}

func mustRead(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
