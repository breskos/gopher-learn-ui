//go:build !(js && wasm)

package wasm

import "github.com/breskos/gopher-learn/model"

func expose(*model.Model) {
	panic("wasm: Expose works in programs built with GOOS=js GOARCH=wasm")
}
