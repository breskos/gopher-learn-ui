//go:build js && wasm

// Command module is the WebAssembly module of the example: it makes
// gopher-learn available to JavaScript. Build it with
//
//	GOOS=js GOARCH=wasm go build -o gopher-learn.wasm ./demo/module
package main

import "github.com/breskos/gopher-learn-ui/wasm"

func main() {
	wasm.Expose()
	select {} // keep the functions alive for JavaScript
}
