// Package data reads the data sets of gopher-learn-data as records, for the
// demo and for writing the test models. It needs the go command, because it
// finds the files in the module cache.
package data

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/breskos/gopher-learn-data/synthetic"
	"github.com/breskos/gopher-learn/model"
)

// Records returns the records of a data set, e.g. "auto/orders.csv".
func Records(path string) ([]model.Record, error) {
	d, ok := synthetic.Lookup(path)
	if !ok {
		return nil, fmt.Errorf("data: no data set %q in gopher-learn-data", path)
	}
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/breskos/gopher-learn-data/synthetic").Output()
	if err != nil {
		return nil, fmt.Errorf("data: finding gopher-learn-data: %w", err)
	}
	return model.LoadRecords(filepath.Join(strings.TrimSpace(string(out)), filepath.FromSlash(d.Path)))
}
