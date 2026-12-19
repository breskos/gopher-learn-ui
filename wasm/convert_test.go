package wasm

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/breskos/gopher-learn/model"
)

type envelopeOf[T any] struct {
	Value T      `json:"value"`
	Error string `json:"error"`
}

func decode[T any](t *testing.T, s string) envelopeOf[T] {
	t.Helper()
	var e envelopeOf[T]
	if err := json.Unmarshal([]byte(s), &e); err != nil {
		t.Fatalf("%s: %v", s, err)
	}
	return e
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestPredictJSON checks the functions behind the JavaScript API against
// the golden predictions, one by one and in a batch.
func TestPredictJSON(t *testing.T) {
	for _, g := range goldenModels {
		t.Run(g.name, func(t *testing.T) {
			m, want := readGolden(t, g.name)
			for i, r := range want.Records {
				e := decode[model.Prediction](t, predictJSON(m, mustJSON(t, r)))
				if e.Error != "" {
					t.Fatalf("record %d: %s", i, e.Error)
				}
				samePrediction(t, i, e.Value, want.Predictions[i])
			}
			e := decode[[]model.Prediction](t, predictBatchJSON(m, mustJSON(t, want.Records)))
			if e.Error != "" || len(e.Value) != len(want.Records) {
				t.Fatalf("batch: %d predictions, error %q", len(e.Value), e.Error)
			}
			for i := range want.Records {
				samePrediction(t, i, e.Value[i], want.Predictions[i])
			}
		})
	}
}

// TestValues checks that JSON numbers, booleans, null and lists become the
// text a record holds.
func TestValues(t *testing.T) {
	for _, c := range []struct {
		v    any
		want string
	}{
		{"91,5 °C", "91,5 °C"},
		{2.5, "2.5"},
		{1e21, "1e+21"},
		{-0.1, "-0.1"},
		{true, "true"},
		{nil, ""},
		{[]any{0.25, -1.0, "3"}, "[0.25, -1, 3]"},
	} {
		got, err := textOf(c.v)
		if err != nil || got != c.want {
			t.Errorf("textOf(%v) = %q, %v; want %q", c.v, got, err, c.want)
		}
	}
	for _, v := range []any{map[string]any{"x": 1.0}, []any{true}} {
		if _, err := textOf(v); err == nil {
			t.Errorf("textOf(%v): no error", v)
		}
	}

	// A record of numbers predicts as the same record of text.
	m, _ := readGolden(t, "linear-regression")
	text := predictJSON(m, []byte(`{"a": "0.5", "b": "2.25", "c": "-1"}`))
	numbers := predictJSON(m, []byte(`{"a": 0.5, "b": 2.25, "c": -1}`))
	if text != numbers {
		t.Errorf("numbers %s, text %s", numbers, text)
	}

	// A vector as a JSON array predicts as the same vector as text.
	tickets, g := readGolden(t, "tickets-trees")
	i := slices.IndexFunc(g.Records, func(r model.Record) bool { return strings.HasPrefix(r["embedding"], "[") })
	r := map[string]any{}
	for k, v := range g.Records[i] {
		r[k] = v
	}
	var list []any
	if err := json.Unmarshal([]byte(g.Records[i]["embedding"]), &list); err != nil {
		t.Fatal(err)
	}
	r["embedding"] = list
	e := decode[model.Prediction](t, predictJSON(tickets, mustJSON(t, r)))
	samePrediction(t, i, e.Value, g.Predictions[i])
}

func TestErrors(t *testing.T) {
	if _, err := load(nil); err == nil || !strings.HasPrefix(err.Error(), "gopher-learn: ") {
		t.Errorf("load(nil): %v", err)
	}
	for _, s := range []string{"{not json", `{"kind":"network","version":2}`, ""} {
		if _, err := load([]byte(s)); err == nil || !strings.HasPrefix(err.Error(), "gopher-learn: reading the model") {
			t.Errorf("load(%q): %v", s, err)
		}
	}
	m, g := readGolden(t, "orders-network")
	bad := map[string]string{}
	for k, v := range g.Records[0] {
		bad[k] = v
	}
	bad["ordered"] = "yesterday"
	for _, c := range []struct {
		got, want string
	}{
		{predictJSON(m, mustJSON(t, bad)), "ordered"},
		{predictJSON(m, []byte(`"text"`)), "a record must be an object"},
		{predictJSON(m, []byte(`null`)), "a record must be an object"},
		{predictJSON(m, nil), "a record must be an object"},
		{predictJSON(m, []byte(`{"weight": {"kg": 2}}`)), `column "weight"`},
		{predictBatchJSON(m, mustJSON(t, []any{g.Records[0], bad})), "record 1:"},
		{predictBatchJSON(m, []byte(`{}`)), "predictBatch takes an array"},
		{predictBatchJSON(m, nil), "predictBatch takes an array"},
	} {
		e := decode[any](t, c.got)
		if !strings.Contains(e.Error, c.want) {
			t.Errorf("%s: error does not contain %q", c.got, c.want)
		}
	}
}

func TestEnvelopeRecovers(t *testing.T) {
	got := envelope(func() (any, error) { panic("boom") })
	if e := decode[any](t, got); e.Error != "gopher-learn: boom" {
		t.Errorf("panic: %s", got)
	}
}

func TestModelInfo(t *testing.T) {
	m, _ := readGolden(t, "orders-network")
	formats := map[string]string{}
	for _, c := range columnValues(m) {
		c := c.(map[string]any)
		formats[c["name"].(string)] = c["kind"].(string) + " " + c["format"].(string)
	}
	for name, want := range map[string]string{"ordered": "date D.M.YYYY hh:mm", "price": "numeric decimal comma, unit €", "express": "boolean "} {
		if formats[name] != want {
			t.Errorf("column %s: %q, want %q", name, formats[name], want)
		}
	}
	if got := stringValues(m.Labels()); len(got) != 2 || got[0] != "late" {
		t.Errorf("labels %v", got)
	}
}
