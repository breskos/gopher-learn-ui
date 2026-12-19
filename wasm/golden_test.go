package wasm

import (
	"context"
	"encoding/json"
	"flag"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/breskos/gopher-learn-ui/internal/data"
	"github.com/breskos/gopher-learn/model"
	"github.com/breskos/gopher-learn/nn"
	"github.com/breskos/gopher-learn/persist"
)

var update = flag.Bool("update", false, "train the test models again and rewrite testdata")

// golden holds records and what native Go predicts for them. The same files
// are checked natively (TestGolden) and in WebAssembly (TestModule), so the
// module is known to predict as native Go.
type golden struct {
	Records     []model.Record     `json:"records"`
	Predictions []model.Prediction `json:"predictions"`
}

// goldenModels are the test models: every learner, and columns with dates,
// durations, units, decimal commas, yes/no, levels, tags, vectors and gaps.
var goldenModels = []struct {
	name   string
	path   string
	config model.Config
	// gap names a column to blank in one extra record, so filling gaps is
	// checked too.
	gap string
}{
	{"orders-network", "auto/orders.csv", model.Config{
		Target: "late", Ignore: []string{"order", "nr"}, Impute: true, Hidden: []int{8},
		Fit: nn.FitConfig{Epochs: 30}, Rand: rand.New(rand.NewPCG(1, 1)),
	}, "weight"},
	{"tickets-trees", "auto/tickets.csv", model.Config{
		Target: "status", Learner: model.Trees, Impute: true,
		Levels: map[string][]string{"tier": {"bronze", "silver", "gold"}},
	}, "embedding"},
	{"linear-regression", "auto/linear.csv", model.Config{
		Target: "y", Task: nn.Regression, Learner: model.Linear,
	}, ""},
}

func TestGolden(t *testing.T) {
	for _, g := range goldenModels {
		t.Run(g.name, func(t *testing.T) {
			if *update {
				writeGolden(t, g.name, g.path, g.config, g.gap)
			}
			m, want := readGolden(t, g.name)
			for i, r := range want.Records {
				got, err := m.Predict(r)
				if err != nil {
					t.Fatalf("record %d: %v", i, err)
				}
				samePrediction(t, i, got, want.Predictions[i])
			}
		})
	}
}

func writeGolden(t *testing.T, name, path string, cfg model.Config, gap string) {
	t.Helper()
	records, err := data.Records(path)
	if err != nil {
		t.Fatal(err)
	}
	records = records[:400]
	m, _, err := model.Train(context.Background(), records, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := persist.SaveModel(filepath.Join("testdata", name+".json"), m); err != nil {
		t.Fatal(err)
	}
	g := golden{Records: records[:40]}
	if gap != "" {
		r := maps.Clone(records[0])
		r[gap] = "n/a"
		g.Records = append(g.Records, r)
	}
	for _, r := range g.Records {
		p, err := m.Predict(r)
		if err != nil {
			t.Fatal(err)
		}
		g.Predictions = append(g.Predictions, p)
	}
	b, err := json.MarshalIndent(g, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("testdata", name+".golden.json"), append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readGolden(t *testing.T, name string) (*model.Model, golden) {
	t.Helper()
	m, err := persist.LoadModel(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return m, readGoldenFile(t, name)
}

func readGoldenFile(t testing.TB, name string) golden {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name+".golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(b, &g); err != nil {
		t.Fatal(err)
	}
	if len(g.Records) == 0 || len(g.Records) != len(g.Predictions) {
		t.Fatalf("%s: %d records, %d predictions", name, len(g.Records), len(g.Predictions))
	}
	return g
}

// samePrediction compares up to a few units in the last place, because the
// math functions of WebAssembly and of native code may round differently.
func samePrediction(t *testing.T, i int, got, want model.Prediction) {
	t.Helper()
	if got.Label != want.Label {
		t.Errorf("record %d: label %q, want %q", i, got.Label, want.Label)
	}
	if !near(got.Value, want.Value) {
		t.Errorf("record %d: value %v, want %v", i, got.Value, want.Value)
	}
	if len(got.Scores) != len(want.Scores) {
		t.Errorf("record %d: %d scores, want %d", i, len(got.Scores), len(want.Scores))
	}
	for k, w := range want.Scores {
		if !near(got.Scores[k], w) {
			t.Errorf("record %d: score %s %v, want %v", i, k, got.Scores[k], w)
		}
	}
}

func near(a, b float64) bool {
	return math.Abs(a-b) <= 1e-12*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

// BenchmarkPredict measures native prediction of the test models, to
// compare with the module (node wasm/js_test.cjs prints its times).
func BenchmarkPredict(b *testing.B) {
	for _, g := range goldenModels {
		b.Run(g.name, func(b *testing.B) {
			m, err := persist.LoadModel(filepath.Join("testdata", g.name+".json"))
			if err != nil {
				b.Fatal(err)
			}
			want := readGoldenFile(b, g.name)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				if _, err := m.Predict(want.Records[i%len(want.Records)]); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
