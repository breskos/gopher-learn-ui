// gopher-learn.js loads a gopher-learn WebAssembly module and gives it a
// JavaScript API that throws errors. Load wasm_exec.js of the Go
// distribution first: it defines Go. Works in browsers and in Node.js.
//
//   const gl = await GopherLearn.init("gopher-learn.wasm");
//   const m = gl.load(modelJSON);
//   m.predict({temperature: "91.5", vendor: "acme"});
//
// See https://pkg.go.dev/github.com/breskos/gopher-learn-ui/wasm
(function (root) {
  "use strict";

  function unwrap(result) {
    if (result.error !== undefined) {
      throw new Error(result.error);
    }
    return result.value;
  }

  // Records and predictions cross as JSON: one call instead of one per
  // value, which is faster.
  function wrapModel(raw) {
    return Object.freeze({
      task: raw.task,
      target: raw.target,
      labels: Object.freeze([...raw.labels]),
      columns: Object.freeze(raw.columns.map((c) => Object.freeze({ ...c }))),
      predict(record) {
        return unwrap(JSON.parse(raw.predict(JSON.stringify(record))));
      },
      predictBatch(records) {
        return unwrap(JSON.parse(raw.predictBatch(JSON.stringify(records))));
      },
    });
  }

  async function bytesOf(source) {
    if (source instanceof ArrayBuffer || ArrayBuffer.isView(source)) {
      return source;
    }
    const response = typeof Response !== "undefined" && source instanceof Response ? source : await fetch(source);
    if (!response.ok) {
      throw new Error(`gopher-learn: loading ${response.url}: ${response.status} ${response.statusText}`);
    }
    return response.arrayBuffer();
  }

  // init loads the module from a URL, a Response or bytes and starts it.
  async function init(source) {
    if (typeof root.Go !== "function") {
      throw new Error("gopher-learn: load wasm_exec.js of the Go distribution first");
    }
    const go = new root.Go();
    const { instance } = await WebAssembly.instantiate(await bytesOf(source), go.importObject);
    go.run(instance); // runs main until it blocks; the module keeps running
    const raw = root.gopherLearnWasm;
    if (raw === undefined) {
      throw new Error("gopher-learn: the module did not call wasm.Expose");
    }
    return Object.freeze({
      load(saved) {
        if (typeof saved === "object" && saved !== null && !ArrayBuffer.isView(saved)) {
          saved = JSON.stringify(saved);
        }
        return wrapModel(unwrap(raw.load(saved)));
      },
      model: raw.model === undefined ? undefined : wrapModel(raw.model),
    });
  }

  root.GopherLearn = Object.freeze({ init });
  if (typeof module === "object" && module.exports) {
    module.exports = root.GopherLearn;
  }
})(globalThis);
