package wasm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/breskos/gopher-learn/model"
	"github.com/breskos/gopher-learn/nn"
	"github.com/breskos/gopher-learn/persist"
)

// formatNumber writes a JavaScript number as the text a record holds, in the
// shortest form that reads back to the same value.
func formatNumber(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// formatList writes the values of a JavaScript array as a list such as
// "[0.12, -0.5]", which model reads for Vector columns.
func formatList(values []string) string {
	return "[" + strings.Join(values, ", ") + "]"
}

// predictionValue turns a prediction into the plain values JavaScript gets:
// {label, scores} for classification, {value} for regression.
func predictionValue(task nn.Task, p model.Prediction) map[string]any {
	if task == nn.Regression {
		return map[string]any{"value": p.Value}
	}
	scores := make(map[string]any, len(p.Scores))
	for k, v := range p.Scores {
		scores[k] = v
	}
	return map[string]any{"label": p.Label, "scores": scores}
}

// columnValues describes the input columns of m for JavaScript.
func columnValues(m *model.Model) []any {
	out := make([]any, len(m.Columns))
	for i, c := range m.Columns {
		out[i] = map[string]any{"name": c.Name, "kind": c.Kind.String(), "format": c.Format()}
	}
	return out
}

// stringValues converts a []string for JavaScript, which takes []any only.
func stringValues(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// load reads a saved model.
func load(b []byte) (*model.Model, error) {
	if b == nil {
		return nil, errors.New("gopher-learn: load takes the saved model as text or a Uint8Array")
	}
	m, err := persist.ReadModel(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("gopher-learn: reading the model: %w", err)
	}
	return m, nil
}

// predictJSON predicts the record in data (JSON) and returns the result as
// JSON: {"value": prediction} or {"error": message}. It never panics, so a
// bad call cannot stop the module.
func predictJSON(m *model.Model, data []byte) string {
	return envelope(func() (any, error) {
		r, err := parseRecord(data)
		if err != nil {
			return nil, err
		}
		p, err := m.Predict(r)
		if err != nil {
			return nil, err
		}
		return predictionValue(m.Task, p), nil
	})
}

// predictBatchJSON is predictJSON for a JSON array of records.
func predictBatchJSON(m *model.Model, data []byte) string {
	return envelope(func() (any, error) {
		var raw []json.RawMessage
		if data == nil || json.Unmarshal(data, &raw) != nil {
			return nil, errors.New("gopher-learn: predictBatch takes an array of records")
		}
		out := make([]any, len(raw))
		for i, d := range raw {
			r, err := parseRecord(d)
			if err != nil {
				return nil, fmt.Errorf("record %d: %w", i, err)
			}
			p, err := m.Predict(r)
			if err != nil {
				return nil, fmt.Errorf("record %d: %w", i, err)
			}
			out[i] = predictionValue(m.Task, p)
		}
		return out, nil
	})
}

func envelope(f func() (any, error)) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = errorJSON(fmt.Sprintf("gopher-learn: %v", r))
		}
	}()
	v, err := f()
	if err != nil {
		return errorJSON(err.Error())
	}
	b, err := json.Marshal(map[string]any{"value": v})
	if err != nil {
		return errorJSON(err.Error())
	}
	return string(b)
}

func errorJSON(msg string) string {
	b, _ := json.Marshal(map[string]string{"error": msg})
	return string(b)
}

// parseRecord reads a record that JavaScript sent as JSON (JSON.stringify
// writes dates as ISO 8601 and leaves out undefined values).
func parseRecord(data []byte) (model.Record, error) {
	var raw map[string]any
	if data == nil || json.Unmarshal(data, &raw) != nil || raw == nil {
		return nil, errors.New("gopher-learn: a record must be an object of column values")
	}
	r := make(model.Record, len(raw))
	for k, v := range raw {
		s, err := textOf(v)
		if err != nil {
			return nil, fmt.Errorf("gopher-learn: column %q: %w", k, err)
		}
		r[k] = s
	}
	return r, nil
}

// textOf turns a value decoded from JSON into the text a record holds.
func textOf(v any) (string, error) {
	switch v := v.(type) {
	case string:
		return v, nil
	case float64:
		return formatNumber(v), nil
	case bool:
		return strconv.FormatBool(v), nil
	case nil:
		return "", nil
	case []any:
		parts := make([]string, len(v))
		for i, e := range v {
			switch e := e.(type) {
			case float64:
				parts[i] = formatNumber(e)
			case string:
				parts[i] = e
			default:
				return "", fmt.Errorf("a list may hold numbers and text only, got %T", e)
			}
		}
		return formatList(parts), nil
	}
	return "", fmt.Errorf("unsupported value %v", v)
}
