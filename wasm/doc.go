/*
Package wasm runs gopher-learn models in the browser and in Node.js: it
exposes a saved [model.Model] to JavaScript, which predicts raw records with
the same results as in Go, without a server.

Build a module with the standard Go compiler:

	//go:build js && wasm

	package main

	import "github.com/breskos/gopher-learn-ui/wasm"

	func main() {
		wasm.Expose()
		select {} // keep the functions alive
	}

	GOOS=js GOARCH=wasm go build -trimpath -ldflags=-s -o gopher-learn.wasm .
	cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .

and use it from JavaScript with wasm_exec.js of the Go distribution and
gopher-learn.js of this package ([Script]):

	<script src="wasm_exec.js"></script>
	<script src="gopher-learn.js"></script>
	<script>
	  const gl = await GopherLearn.init("gopher-learn.wasm");
	  const m = gl.load(await (await fetch("model.json")).text()); // the model of the demo
	  const p = m.predict({ordered: "03.05.2026 18:24", packing: "39 min", price: "€ 189,11",
	                       discount: "4 %", express: "ja", weight: "17,8 kg"});
	  // p = {label: "late", scores: {late: 0.820, "on time": 0.180}}
	</script>

# The JavaScript API

GopherLearn.init(source) loads the module from a URL, a Response or bytes and
returns an object with:

  - load(json): reads a model saved with persist.SaveModel, given as text,
    bytes or a parsed object; returns a model
  - model: the model compiled into the module with [ExposeModel], if any

A model has:

  - predict(record): the prediction for one record, {label, scores} for
    classification and {value} for regression
  - predictBatch(records): the predictions for an array of records
  - task ("classification" or "regression"), target, labels (the classes)
    and columns ({name, kind, format} for every input column, for example
    to build a form)

A record maps column names to values as in a CSV file: text, numbers,
booleans, null or undefined for a missing value, and arrays of numbers for
Vector columns. Records cross to Go as JSON, so a Date becomes its ISO 8601
text (it fits a column trained on ISO dates; format other layouts yourself),
and NaN and Infinity, which JSON lacks, count as missing. Errors, such as a
value that does not fit its column, are thrown as JavaScript Error with the
message of Go.

# Embedding a model

With [ExposeModel], the model is part of the module and needs no download:

	//go:embed model.json
	var saved []byte

	func main() {
		m, err := persist.ReadModel(bytes.NewReader(saved))
		if err != nil {
			panic(err)
		}
		wasm.ExposeModel(m)
		select {}
	}

# Size and speed

A module with a model.Model is about 4.8 MB, 1.3 MB with gzip, which web
servers usually apply. In Node.js on an Apple M-series machine, a prediction
from JavaScript takes about 15 to 50 µs for the test models (native Go: 0.15
to 2.6 µs), most of it for crossing between JavaScript and Go and for
decoding the record; predictBatch takes about a third less per record. That is 20,000 or
more predictions per second, plenty for a page that predicts as you type.
The tests check that the module predicts as native Go on the same models.

See the demo folder of the repository for a page that builds a form from the columns of a model
and predicts as you type.
*/
package wasm

import _ "embed"

// Global is the name of the global JavaScript object that [Expose] and
// [ExposeModel] create and gopher-learn.js reads.
const Global = "gopherLearnWasm"

// Script is gopher-learn.js, the JavaScript that loads a module and wraps
// [Global] in the API described above, with errors thrown as exceptions.
// It is also in the package directory; a Go server can serve it from here.
//
//go:embed gopher-learn.js
var Script string
