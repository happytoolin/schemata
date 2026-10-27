package compare

import (
	"math"
	"testing"

	"github.com/happytoolin/velo/examples/rules"
	"github.com/happytoolin/velo/internal/velotest"
)

func TestGaugeParity(t *testing.T) {
	negative := math.Copysign(0, -1)
	for _, model := range []rules.Gauge{
		{},
		{Offset: negative, Unit: rules.Unit{Name: "kPa"}, Shell: rules.Unit{Code: 1}},
		{Scale: float32(negative), Bias: negative, Spare: rules.Unit{Code: 1}},
		{Offset: math.NaN(), Scale: 2, Bias: math.NaN(), Unit: rules.Unit{Code: 1}, Spare: rules.Unit{Name: "x"}},
	} {
		checkGauge(t, model)
	}
}

// FuzzPresence compares the presence rules on floats, including -0 and NaN,
// and on value structs.
func FuzzPresence(f *testing.F) {
	f.Add(math.Copysign(0, -1), 0.0, math.Copysign(0, -1), "", 1, "", 0, "", 1)
	f.Add(math.NaN(), 2.0, 0.0, "kPa", 0, "x", 1, "", 0)
	f.Fuzz(func(t *testing.T, offset, scale, bias float64, unit string, unitCode int, spare string, spareCode int, shell string, shellCode int) {
		checkGauge(t, rules.Gauge{
			Offset: offset, Scale: float32(scale), Bias: bias, Unit: rules.Unit{Name: unit, Code: unitCode},
			Spare: rules.Unit{Name: spare, Code: spareCode}, Shell: rules.Unit{Name: shell, Code: shellCode},
		})
	})
}

func checkGauge(t *testing.T, model rules.Gauge) {
	t.Helper()
	velotest.Modes(t, &model, playgroundIssues(nil, &model))
}
