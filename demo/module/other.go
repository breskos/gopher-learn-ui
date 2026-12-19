//go:build !(js && wasm)

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "build this program for WebAssembly: GOOS=js GOARCH=wasm go build ./demo/module")
	os.Exit(2)
}
