//go:build js && wasm

package wasm

import (
	"syscall/js"

	"github.com/breskos/gopher-learn/model"
)

// expose sets the global object for Expose and ExposeModel.
func expose(m *model.Model) {
	js.Global().Set(Global, js.ValueOf(api(m)))
}

// The functions take and return text: JSON crosses between JavaScript and
// Go in one call, which is faster than reading a record value by value.
func api(m *model.Model) map[string]any {
	obj := map[string]any{
		"load": js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) != 1 {
				return failure("gopher-learn: load takes the saved model")
			}
			loaded, err := load(bytesOf(args[0]))
			if err != nil {
				return failure(err.Error())
			}
			return js.ValueOf(map[string]any{"value": modelObject(loaded)})
		}),
	}
	if m != nil {
		obj["model"] = modelObject(m)
	}
	return obj
}

func failure(msg string) js.Value {
	return js.ValueOf(map[string]any{"error": msg})
}

// bytesOf reads text or a Uint8Array.
func bytesOf(v js.Value) []byte {
	if v.Type() == js.TypeString {
		return []byte(v.String())
	}
	if v.InstanceOf(js.Global().Get("Uint8Array")) {
		b := make([]byte, v.Get("length").Int())
		js.CopyBytesToGo(b, v)
		return b
	}
	return nil
}

func modelObject(m *model.Model) map[string]any {
	call := func(f func(*model.Model, []byte) string) js.Func {
		return js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) != 1 || args[0].Type() != js.TypeString {
				return f(m, nil)
			}
			return f(m, []byte(args[0].String()))
		})
	}
	return map[string]any{
		"task":         m.Task.String(),
		"target":       m.Target,
		"labels":       stringValues(m.Labels()),
		"columns":      columnValues(m),
		"predict":      call(predictJSON),
		"predictBatch": call(predictBatchJSON),
	}
}
