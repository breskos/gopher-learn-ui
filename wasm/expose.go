package wasm

import "github.com/breskos/gopher-learn/model"

// Expose makes gopher-learn available to JavaScript: it sets the global
// object named by [Global], which gopher-learn.js ([Script]) turns into the
// API described in the package documentation. Call it at the start of main
// and then block (select {}), because the functions stop working when main
// returns. It works in programs built with GOOS=js GOARCH=wasm and panics
// elsewhere.
func Expose() {
	expose(nil)
}

// ExposeModel is Expose with a model compiled into the module, for example
// with //go:embed and persist.ReadModel; JavaScript finds it as model.
func ExposeModel(m *model.Model) {
	if m == nil {
		panic("wasm: ExposeModel needs a model")
	}
	expose(m)
}
