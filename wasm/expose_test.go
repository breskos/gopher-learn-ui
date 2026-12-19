//go:build !(js && wasm)

package wasm

import "testing"

func TestExposeNeedsWebAssembly(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expose outside WebAssembly: no panic")
		}
	}()
	Expose()
}
