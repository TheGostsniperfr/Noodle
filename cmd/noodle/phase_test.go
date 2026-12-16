package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const phasesExample = "../../examples/phases"

// renderXML renders the example with args and returns the draw.io file.
func renderXML(t *testing.T, args ...string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out.drawio")
	require.NoError(t, renderCommand(append([]string{phasesExample, "-o", out}, args...)))
	raw, err := os.ReadFile(out)
	require.NoError(t, err)
	return string(raw)
}

// cellIDs returns which of ids have a cell of their own in the draw.io XML.
func cellIDs(xml string, ids ...string) map[string]bool {
	got := map[string]bool{}
	for _, id := range ids {
		got[id] = strings.Contains(xml, `id="`+id+`"`)
	}
	return got
}

func TestRender_Phase(t *testing.T) {
	t.Parallel()
	all := []string{"web", "legacy", "orders", "bus", "erp"}

	tests := []struct {
		name string
		args []string
		want map[string]bool
	}{
		{"no phase draws every box, the design canvas", []string{"-view", "map"},
			map[string]bool{"web": true, "legacy": true, "orders": true, "bus": true, "erp": true}},
		{"S0 draws the legacy only", []string{"-view", "map", "-phase", "S0"},
			map[string]bool{"web": true, "legacy": true, "orders": false, "bus": false, "erp": false}},
		{"S1 adds the order service and the bus", []string{"-view", "map", "-phase", "S1"},
			map[string]bool{"web": true, "legacy": true, "orders": true, "bus": true, "erp": false}},
		{"S2 swaps the legacy ERP for the new one", []string{"-view", "map", "-phase", "S2"},
			map[string]bool{"web": true, "legacy": false, "orders": true, "bus": true, "erp": true}},
		{"a diff view sharing map's layout keeps what S2 removes", []string{"-view", "map-diff", "-phase", "S2"},
			map[string]bool{"web": true, "legacy": true, "orders": true, "bus": true, "erp": true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, cellIDs(renderXML(t, tt.args...), all...))
		})
	}

	t.Run("the same box sits at the same place in every phase", func(t *testing.T) {
		t.Parallel()
		geom := func(xml string) string {
			i := strings.Index(xml, `id="orders"`)
			require.GreaterOrEqual(t, i, 0)
			j := strings.Index(xml[i:], "<mxGeometry")
			return xml[i+j : i+j+strings.Index(xml[i+j:], "/>")]
		}
		assert.Equal(t, geom(renderXML(t, "-view", "map", "-phase", "S1")), geom(renderXML(t, "-view", "map", "-phase", "S2")))
	})

	t.Run("the diff marks what the phase adds and removes", func(t *testing.T) {
		t.Parallel()
		xml := renderXML(t, "-view", "map-diff", "-phase", "S2")

		assert.Contains(t, xml, "+ S2")
		assert.Contains(t, xml, "− removed")
	})

	t.Run("an unknown phase fails with the declared ones", func(t *testing.T) {
		t.Parallel()
		err := renderCommand([]string{phasesExample, "-view", "map", "-phase", "S9"})

		require.Error(t, err)
		assert.Contains(t, err.Error(), `phase "S9" is not one of S0, S1, S2`)
	})
}
