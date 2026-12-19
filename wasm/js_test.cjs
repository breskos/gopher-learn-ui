// js_test.cjs tests gopher-learn.js in Node.js against the golden files of
// the Go tests: the module must predict as native Go, and errors must be
// thrown. CI runs it; locally:
//
//   go run ./demo/build
//   node wasm/js_test.cjs "$(go env GOROOT)/lib/wasm/wasm_exec.js" demo/web/gopher-learn.wasm
"use strict";

const fs = require("fs");
const path = require("path");
const assert = require("assert");

const [execJS, modulePath] = process.argv.slice(2);
if (!execJS || !modulePath) {
  console.error("usage: node js_test.cjs wasm_exec.js module.wasm");
  process.exit(2);
}
globalThis.fs ??= fs;
globalThis.path ??= path;
require(path.resolve(execJS));
const GopherLearn = require("./gopher-learn.js");

const testdata = path.join(__dirname, "testdata");
const near = (a, b) => Math.abs(a - b) <= 1e-12 * Math.max(1, Math.abs(a), Math.abs(b));

function samePrediction(got, want, where) {
  assert.strictEqual(got.label, want.label, `${where}: label`);
  if (want.value !== undefined) {
    assert.ok(near(got.value, want.value), `${where}: value ${got.value}, want ${want.value}`);
  }
  for (const [k, v] of Object.entries(want.scores ?? {})) {
    assert.ok(near(got.scores[k], v), `${where}: score ${k} ${got.scores[k]}, want ${v}`);
  }
}

(async () => {
  const gl = await GopherLearn.init(fs.readFileSync(modulePath));
  assert.strictEqual(gl.model, undefined, "no embedded model");

  for (const name of ["orders-network", "tickets-trees", "linear-regression"]) {
    const saved = fs.readFileSync(path.join(testdata, `${name}.json`), "utf8");
    const golden = JSON.parse(fs.readFileSync(path.join(testdata, `${name}.golden.json`), "utf8"));
    for (const m of [gl.load(saved), gl.load(JSON.parse(saved)), gl.load(new TextEncoder().encode(saved))]) {
      golden.records.forEach((r, i) => samePrediction(m.predict(r), golden.predictions[i], `${name} record ${i}`));
      m.predictBatch(golden.records).forEach((p, i) => samePrediction(p, golden.predictions[i], `${name} batch ${i}`));
    }

    const m = gl.load(saved);
    const n = 2000;
    const start = performance.now();
    for (let i = 0; i < n; i++) {
      m.predict(golden.records[i % golden.records.length]);
    }
    const us = ((performance.now() - start) * 1000) / n;
    const batch = Array.from({ length: n }, (_, i) => golden.records[i % golden.records.length]);
    const startBatch = performance.now();
    m.predictBatch(batch);
    const usBatch = ((performance.now() - startBatch) * 1000) / n;
    console.log(`${name}: ${golden.records.length} records as in Go; ${us.toFixed(1)} µs per predict, ${usBatch.toFixed(1)} µs per record in predictBatch`);
  }

  // Errors are thrown with the message of Go.
  const orders = gl.load(fs.readFileSync(path.join(testdata, "orders-network.json"), "utf8"));
  assert.throws(() => gl.load("{not json"), /^Error: gopher-learn: reading the model/);
  assert.throws(() => orders.predict({ ordered: "yesterday" }), /ordered/);
  assert.throws(() => orders.predict("text"), /a record must be an object/);
  assert.throws(() => orders.predictBatch({}), /predictBatch takes an array/);
  assert.deepStrictEqual(orders.labels, ["late", "on time"]);
  assert.ok(Object.isFrozen(orders));

  await assert.rejects(GopherLearn.init(Buffer.from("not wasm")), WebAssembly.CompileError);
  console.log("ok");
  process.exit(0);
})().catch((e) => {
  console.error(e);
  process.exit(1);
});
