# gopher-learn-ui

Run [gopher-learn](https://github.com/breskos/gopher-learn) models in the browser and in Node.js: the same predictions as in Go, without a server.

[![Go Reference](https://pkg.go.dev/badge/github.com/breskos/gopher-learn-ui/wasm.svg)](https://pkg.go.dev/github.com/breskos/gopher-learn-ui/wasm)

gopher-learn itself is a pure Go library with no JavaScript. This repository holds everything for the browser: the Go package [`wasm`](wasm) that exposes a model to JavaScript, [`gopher-learn.js`](wasm/gopher-learn.js) with the JavaScript API, and a [demo](demo) page.

## Try it

```bash
git clone https://github.com/breskos/gopher-learn-ui
cd gopher-learn-ui
go run ./demo/build -serve localhost:8080
```

Open http://localhost:8080: a page that predicts whether a shop order will be late. The build trains gradient-boosted trees on [`auto/orders.csv`](https://github.com/breskos/gopher-learn-data/tree/main/synthetic/auto) of gopher-learn-data, whose columns hide dates (`03.05.2026 18:24`), durations (`39 min`), prices (`€ 189,11`), percentages, yes/no (`ja`/`nein`) and weights with gaps; it builds the module and serves [demo/web](demo/web). The form is built from the columns of the model, and the prediction follows every keystroke.

## Your own model

Build a module that exposes gopher-learn to JavaScript:

```go
//go:build js && wasm

package main

import "github.com/breskos/gopher-learn-ui/wasm"

func main() {
	wasm.Expose()
	select {} // keep the functions alive
}
```

```bash
GOOS=js GOARCH=wasm go build -trimpath -ldflags=-s -o gopher-learn.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
```

Copy [`wasm/gopher-learn.js`](wasm/gopher-learn.js) next to it (a Go server can also serve `wasm.Script`) and load a model saved with `persist.SaveModel` or `gopher-learn train`:

```html
<script src="wasm_exec.js"></script>
<script src="gopher-learn.js"></script>
<script type="module">
  const gl = await GopherLearn.init("gopher-learn.wasm");
  const m = gl.load(await (await fetch("model.json")).text());

  const p = m.predict({ordered: "03.05.2026 18:24", packing: "39 min", price: "€ 189,11",
                       discount: "4 %", express: "ja", weight: "17,8 kg"});
  // p = {label: "late", scores: {late: 0.820, "on time": 0.180}}
</script>
```

| Call | Result |
| --- | --- |
| `GopherLearn.init(source)` | loads the module from a URL, a `Response` or bytes |
| `gl.load(saved)` | a model from the saved JSON, as text, bytes or a parsed object |
| `gl.model` | the model compiled into the module with `wasm.ExposeModel`, if any |
| `m.predict(record)` | `{label, scores}` for classification, `{value}` for regression |
| `m.predictBatch(records)` | an array of predictions |
| `m.task`, `m.target`, `m.labels`, `m.columns` | what the model predicts and reads; `columns` holds `{name, kind, format}`, e.g. to build a form |

A record maps column names to values as in a CSV file: text, numbers, booleans, `null` or a missing key for a missing value, arrays of numbers for `Vector` columns. All formats of gopher-learn [models](https://github.com/breskos/gopher-learn/blob/master/docs/model.md) work as in Go. Records cross to Go as JSON, so a `Date` becomes ISO 8601 text and `NaN` counts as missing. Errors are thrown as `Error` with the message of Go, for example `model: invalid value: column "weight": "schwer" is not a number with decimal separator ',' and unit "kg"`.

With `wasm.ExposeModel`, the model is compiled into the module (`//go:embed model.json`), so the page loads one file; see the [package documentation](https://pkg.go.dev/github.com/breskos/gopher-learn-ui/wasm).

## Size and speed

A module with a `model.Model` is about 4.8 MB, 1.3 MB with gzip, which web servers usually apply. In Node.js on an Apple M-series machine, a prediction from JavaScript takes about 15 to 50 µs for the test models (native Go: 0.15 to 2.6 µs), most of it for crossing between JavaScript and Go; `predictBatch` takes about a third less per record. That is 20,000 or more predictions per second.

## How it is checked

The test models in [wasm/testdata](wasm/testdata) (a network, trees and a linear model on columns with dates, durations, units, decimal commas, yes/no, levels, tags, vectors and gaps) are checked against predictions saved by native Go: natively, in WebAssembly (Node.js) and through `gopher-learn.js`. CI also reports the size of the module and fails above 2 MB with gzip.

```bash
go test ./...
GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./wasm
go run ./demo/build && node wasm/js_test.cjs "$(go env GOROOT)/lib/wasm/wasm_exec.js" demo/web/gopher-learn.wasm
```

`go test ./wasm -run TestGolden -update` trains the test models again from gopher-learn-data.

## License

Apache-2.0, as gopher-learn.
