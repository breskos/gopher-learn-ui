// Command build prepares the WebAssembly example: it trains a model on
// the orders of gopher-learn-data, builds the module, copies the JavaScript it needs into
// the web folder and, with -serve, serves the page.
//
//	go run ./demo/build -serve localhost:8080
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/breskos/gopher-learn-ui/internal/data"
	"github.com/breskos/gopher-learn-ui/wasm"
	"github.com/breskos/gopher-learn/model"
	"github.com/breskos/gopher-learn/persist"
)

func main() {
	dir := flag.String("dir", filepath.Join("demo", "web"), "the web folder")
	serve := flag.String("serve", "", "serve the web folder at this address after building, e.g. localhost:8080")
	flag.Parse()
	if err := build(*dir); err != nil {
		log.Fatal(err)
	}
	if *serve != "" {
		fmt.Printf("open http://%s\n", *serve)
		log.Fatal(http.ListenAndServe(*serve, http.FileServer(http.Dir(*dir))))
	}
}

func build(dir string) error {
	// 1. A model that reads dates, durations, prices, percentages, yes/no
	// and weights with gaps, as they come from a shop system.
	records, err := data.Records("auto/orders.csv")
	if err != nil {
		return err
	}
	m, _, err := model.Train(context.Background(), records, model.Config{
		Target:  "late",
		Ignore:  []string{"order", "nr", "shop"},
		Learner: model.Trees,
		Impute:  true,
		Rand:    rand.New(rand.NewPCG(7, 7)), // the same model on every build
	})
	if err != nil {
		return err
	}
	if err := persist.SaveModel(filepath.Join(dir, "model.json"), m); err != nil {
		return err
	}
	sample := records[0]
	delete(sample, "late")
	b, err := json.MarshalIndent(sample, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "sample.json"), b, 0o644); err != nil {
		return err
	}

	// 2. The module.
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s", "-o", filepath.Join(dir, "gopher-learn.wasm"), "./demo/module")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("building the module: %w", err)
	}

	// 3. The JavaScript: wasm_exec.js of this Go and gopher-learn.js.
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	execJS, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "wasm_exec.js"), execJS, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "gopher-learn.js"), []byte(wasm.Script), 0o644); err != nil {
		return err
	}
	fmt.Printf("built %s\n", dir)
	return nil
}
