package model_test

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"testing/quick"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TheGostsniperfr/Noodle/internal/model"
)

// phasedModel is a landscape in three phases: legacy lives S0-S1, bus arrives at S1, new
// replaces legacy at S2, and app lives throughout.
const phasedModel = modelHead + `phases: [S0, S1, S2]
elements:
  - {id: z, kind: region, title: Z}
  - {id: app, kind: frontend, parent: z, title: App}
  - {id: legacy, kind: backend, parent: z, title: Legacy, until: S2}
  - {id: bus, kind: bus, parent: z, title: Bus, since: S1}
  - {id: new, kind: backend, parent: z, title: New, since: S2}
connections:
  - {id: c-app-legacy, from: app, to: legacy, kind: flow}
  - {id: c-app-bus, from: app, to: bus, kind: async}
  - {id: c-bus-new, from: bus, to: new, kind: async}
  - {id: c-bus-legacy, from: bus, to: legacy, kind: async}
`

const phasedLayout = layoutHead + `canvas: {width: 900, height: 400}
elements:
  z: {x: 0, y: 0, w: 860, h: 300}
  app: {x: 20, y: 40, w: 160, h: 80}
  bus: {x: 300, y: 40, w: 160, h: 80}
  legacy: {x: 600, y: 20, w: 160, h: 80}
  new: {x: 600, y: 180, w: 160, h: 80}
edges:
  c-app-legacy: {from: app.top, to: legacy.top, waypoints: [[100, 10], [680, 10]]}
  c-app-bus: {from: app.right, to: bus.left}
  c-bus-new: {from: bus.bottom, to: new.left, waypoints: [[380, 220]]}
  c-bus-legacy: {from: bus.right, to: legacy.left}
`

func TestCheck_Phases(t *testing.T) {
	t.Parallel()
	view := viewHead + "type: topology\n"
	tests := []struct {
		name          string
		model, view   string
		wantID, inMsg string
	}{
		{"unknown phase in since", strings.Replace(phasedModel, "since: S1}", "since: S9}", 1), view, "bus", `since "S9" is not a phase, want one of S0, S1, S2`},
		{"until not after since", strings.Replace(phasedModel, "title: Bus, since: S1}", "title: Bus, since: S1, until: S1}", 1), view, "bus", `until "S1" must come after since "S1"`},
		{"bounds without phases", strings.Replace(phasedModel, "phases: [S0, S1, S2]\n", "", 1), view, "legacy", "until needs phases declared in the model"},
		{"status in a phased model", strings.Replace(phasedModel, "title: App}", "title: App, status: planned}", 1), view, "app", "status and target are computed per phase"},
		{"repeated phase", strings.Replace(phasedModel, "[S0, S1, S2]", "[S0, S1, S1]", 1), view, "phases", `phase "S1" is empty or repeated`},
		{"edge outlives its end", strings.Replace(phasedModel, "{id: c-app-bus, from: app, to: bus, kind: async}", "{id: c-app-bus, from: app, to: bus, kind: async, since: S0}", 1), view, "c-app-bus", "lives outside the life of its ends app and bus"},
		{"ends never meet", phasedModel + "  - {id: c-legacy-new, from: legacy, to: new, kind: flow}\n", view, "c-legacy-new", "never live in the same phase"},
		{"child outside its zone", strings.Replace(phasedModel, "{id: z, kind: region, title: Z}", "{id: z, kind: region, title: Z, until: S2}", 1), view, "new", "lives outside its parent zone z"},
		{"view phase unknown", phasedModel, view + "phase: S7\n", "v", `phase "S7" is not one of S0, S1, S2`},
		{"view phase without model phases", modelHead + "elements:\n  - {id: a, kind: backend, title: A}\n", view + "phase: S0\n", "v", "declares no phases"},
		{"layout names a missing view", phasedModel, view + "layout: nope\n", "v", `layout "nope" is not a topology view`},
		{"layout names the view itself", phasedModel, view + "layout: v\n", "v", "layout names the view itself"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := system(t, tt.model, tt.view, phasedLayout)

			findings := model.Check(s)

			var hit bool
			for _, f := range findings {
				hit = hit || (f.ID == tt.wantID && strings.Contains(f.Msg, tt.inMsg))
			}
			assert.True(t, hit, "want %s: %q in %v", tt.wantID, tt.inMsg, findings)
		})
	}

	t.Run("a valid phased model checks clean", func(t *testing.T) {
		t.Parallel()
		s := system(t, phasedModel, view+"phase: S1\n", phasedLayout)

		assert.Empty(t, model.Check(s))
	})
}

func TestCheck_SharedLayout(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(dir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	}
	write("model.yaml", phasedModel)
	write("views/map.yaml", viewHead+"type: topology\n")
	write("views/map-diff.yaml", viewHead+"type: topology\nstate: diff\nlayout: map\n")
	write("layouts/map.yaml", phasedLayout)

	s, err := model.LoadSystem(dir)
	require.NoError(t, err)

	assert.Empty(t, model.Check(s))
	require.Contains(t, s.Layouts, "map-diff")
	assert.Equal(t, s.Layouts["map"].Elements, s.Layouts["map-diff"].Elements)

	t.Run("a view with layout: and its own file is reported", func(t *testing.T) {
		write("layouts/map-diff.yaml", phasedLayout)
		s, err := model.LoadSystem(dir)
		require.NoError(t, err)

		var msgs []string
		for _, f := range model.Check(s) {
			msgs = append(msgs, f.Msg)
		}
		assert.Contains(t, strings.Join(msgs, "\n"), "has both layout: map and its own layouts/map-diff.yaml")
	})
}

type drawn struct{ elements, edges map[string]string }

func project(t *testing.T, s *model.System, phase string) drawn {
	t.Helper()
	p, err := s.AtPhase("v", phase)
	require.NoError(t, err)
	require.Empty(t, model.Check(p), "the projection at %s must check", phase)
	d := drawn{map[string]string{}, map[string]string{}}
	for _, e := range p.Model.Elements {
		d.elements[e.ID] = e.Status
	}
	for _, c := range p.Model.Connections {
		d.edges[c.ID] = c.Status
	}
	for id := range p.Layouts["v"].Elements {
		assert.Contains(t, d.elements, id, "layout keeps only drawn elements")
	}
	return d
}

func TestAtPhase(t *testing.T) {
	t.Parallel()
	plain := system(t, phasedModel, viewHead+"type: topology\n", phasedLayout)
	diff := system(t, phasedModel, viewHead+"type: topology\nstate: diff\n", phasedLayout)

	tests := []struct {
		name     string
		s        *model.System
		phase    string
		elements map[string]string
		edges    map[string]string
	}{
		{"plain, first phase", plain, "S0",
			map[string]string{"z": "", "app": "", "legacy": ""},
			map[string]string{"c-app-legacy": ""}},
		{"plain, middle phase", plain, "S1",
			map[string]string{"z": "", "app": "", "legacy": "", "bus": ""},
			map[string]string{"c-app-legacy": "", "c-app-bus": "", "c-bus-legacy": ""}},
		{"plain, last phase", plain, "S2",
			map[string]string{"z": "", "app": "", "bus": "", "new": ""},
			map[string]string{"c-app-bus": "", "c-bus-new": ""}},
		{"diff, first phase adds and removes nothing", diff, "S0",
			map[string]string{"z": "", "app": "", "legacy": ""},
			map[string]string{"c-app-legacy": ""}},
		{"diff, middle phase adds the bus", diff, "S1",
			map[string]string{"z": "", "app": "", "legacy": "", "bus": "planned"},
			map[string]string{"c-app-legacy": "", "c-app-bus": "planned", "c-bus-legacy": "planned"}},
		{"diff, last phase replaces legacy with new", diff, "S2",
			map[string]string{"z": "", "app": "", "bus": "", "legacy": "deprecated", "new": "planned"},
			map[string]string{"c-app-legacy": "deprecated", "c-app-bus": "", "c-bus-legacy": "deprecated", "c-bus-new": "planned"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := project(t, tt.s, tt.phase)

			assert.Equal(t, tt.elements, d.elements)
			assert.Equal(t, tt.edges, d.edges)
		})
	}

	t.Run("no phase draws everything, as before", func(t *testing.T) {
		t.Parallel()
		p, err := plain.AtPhase("v", "")
		require.NoError(t, err)
		assert.Same(t, plain, p)
		assert.Empty(t, model.Check(p))
	})

	t.Run("the view's phase is the default, the argument wins", func(t *testing.T) {
		t.Parallel()
		s := system(t, phasedModel, viewHead+"type: topology\nphase: S0\n", phasedLayout)
		p0, err := s.AtPhase("v", "")
		require.NoError(t, err)
		p2, err := s.AtPhase("v", "S2")
		require.NoError(t, err)
		assert.Len(t, p0.Model.Elements, 3)
		assert.Len(t, p2.Model.Elements, 4)
	})

	t.Run("an unknown phase lists the phases", func(t *testing.T) {
		t.Parallel()
		_, err := plain.AtPhase("v", "S9")
		require.Error(t, err)
		assert.Contains(t, err.Error(), `phase "S9" is not one of S0, S1, S2`)
	})
}

// randomModel builds a valid phased model: a chain of zones and elements with random
// bounds, and edges between elements that share at least one phase.
func randomModel(r *rand.Rand) (string, string, int) {
	n := 2 + r.Intn(4)
	phases := make([]string, n)
	for i := range phases {
		phases[i] = fmt.Sprintf("P%d", i)
	}
	type el struct {
		id           string
		since, until int
	}
	var els []el
	var b strings.Builder
	var lay strings.Builder
	fmt.Fprintf(&b, "%sphases: [%s]\nelements:\n", modelHead, strings.Join(phases, ", "))
	lay.WriteString(layoutHead + "canvas: {width: 4000, height: 400}\nelements:\n")
	k := 3 + r.Intn(6)
	for i := 0; i < k; i++ {
		s := r.Intn(n)
		u := s + 1 + r.Intn(n-s)
		e := el{fmt.Sprintf("e%d", i), s, u}
		els = append(els, e)
		fmt.Fprintf(&b, "  - {id: %s, kind: backend, title: E%d", e.id, i)
		if s > 0 {
			fmt.Fprintf(&b, ", since: %s", phases[s])
		}
		if u < n {
			fmt.Fprintf(&b, ", until: %s", phases[u])
		}
		b.WriteString("}\n")
		fmt.Fprintf(&lay, "  %s: {x: %d, y: 100, w: 160, h: 80}\n", e.id, 40+i*300)
	}
	b.WriteString("connections:\n")
	lay.WriteString("edges:\n")
	for i := 0; i+1 < len(els); i++ {
		a, c := els[i], els[i+1]
		if max(a.since, c.since) < min(a.until, c.until) {
			id := fmt.Sprintf("c%d", i)
			fmt.Fprintf(&b, "  - {id: %s, from: %s, to: %s, kind: flow}\n", id, a.id, c.id)
			fmt.Fprintf(&lay, "  %s: {from: %s.right, to: %s.left}\n", id, a.id, c.id)
		}
	}
	return b.String(), lay.String(), n
}

func TestAtPhase_Property(t *testing.T) {
	t.Parallel()
	cfg := &quick.Config{MaxCount: 200}
	prop := func(seed int64) bool {
		r := rand.New(rand.NewSource(seed))
		m, l, n := randomModel(r)
		for _, state := range []string{"", "state: diff\n"} {
			s := system(t, m, viewHead+"type: topology\n"+state, l)
			if len(model.Check(s)) > 0 {
				t.Logf("seed %d: full model does not check: %v", seed, model.Check(s))
				return false
			}
			prev := map[string]bool{}
			for i := 0; i < n; i++ {
				ph := fmt.Sprintf("P%d", i)
				p, err := s.AtPhase("v", ph)
				if err != nil || len(model.Check(p)) > 0 {
					t.Logf("seed %d phase %s: %v %v", seed, ph, err, model.Check(p))
					return false
				}
				at := map[string]bool{}
				ids := map[string]bool{}
				for _, e := range p.Model.Elements {
					ids[e.ID] = true
					if e.Status != "deprecated" {
						at[e.ID] = true
					}
					// Property 2: added exactly when it lives now and not before.
					if state != "" && i > 0 {
						if (e.Status == "planned") != (at[e.ID] && !prev[e.ID]) {
							return false
						}
						if (e.Status == "deprecated") != (!at[e.ID] && prev[e.ID]) {
							return false
						}
					}
				}
				// Property 1: every drawn edge has both ends drawn.
				for _, c := range p.Model.Connections {
					if !ids[c.From] || !ids[c.To] {
						return false
					}
				}
				if state != "" && i > 0 {
					for id := range prev {
						if !at[id] && !ids[id] {
							t.Logf("seed %d: %s ended at %s but is not drawn as removed", seed, id, ph)
							return false
						}
					}
				}
				prev = at
			}
		}
		return true
	}
	require.NoError(t, quick.Check(prop, cfg))
}

func TestLives_InheritFromZoneAndEnds(t *testing.T) {
	t.Parallel()
	s := system(t, phasedModel, viewHead+"type: topology\n", phasedLayout)

	elements, edges := s.Model.Lives()

	got := map[string]model.Life{}
	for _, id := range []string{"app", "legacy", "bus", "new"} {
		got[id] = elements[id]
	}
	assert.Equal(t, map[string]model.Life{"app": {0, 3}, "legacy": {0, 2}, "bus": {1, 3}, "new": {2, 3}}, got)
	keys := make([]string, 0, len(edges))
	for k := range edges {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	assert.Equal(t, []string{"c-app-bus", "c-app-legacy", "c-bus-legacy", "c-bus-new"}, keys)
	assert.Equal(t, model.Life{1, 2}, edges["c-bus-legacy"])
}
