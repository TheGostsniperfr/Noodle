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
		{"view phase on a sequence view", phasedModel, viewHead + "type: sequence\nphase: S1\n", "v", "phase is for topology views, v is a sequence view (ADR-0031); phases: S0, S1, S2"},
		{"reference outlives its end", phasedModel + "references:\n  - {id: r-bus-app, from: bus, to: app, kind: reads, since: S0}\n", view, "r-bus-app", "lives outside the life of its ends bus and app"},
		{"route outlives its end", phasedModel + "routes:\n  - {id: rt-bus-legacy, from: bus, to: legacy, kind: binding, until: S2, since: S0}\n", view, "rt-bus-legacy", "lives outside the life of its ends bus and legacy"},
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

// files writes a system from relative paths to contents.
func files(t *testing.T, fs map[string]string) *model.System {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range fs {
		p := filepath.Join(dir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	}
	s, err := model.LoadSystem(dir)
	require.NoError(t, err)
	return s
}

func TestCheck_Phases_SharedLayout(t *testing.T) {
	t.Parallel()
	topo := viewHead + "type: topology\n"
	tests := []struct {
		name          string
		fs            map[string]string
		wantID, inMsg string
	}{
		{"the named view has no layout file", map[string]string{
			"model.yaml": phasedModel, "views/map.yaml": topo, "views/v.yaml": topo + "layout: map\n"},
			"v", `layout "map" has no layouts/map.yaml`},
		{"layout on a non-topology view", map[string]string{
			"model.yaml": phasedModel, "views/map.yaml": topo, "layouts/map.yaml": phasedLayout,
			"views/v.yaml": viewHead + "type: sequence\nlayout: map\n"},
			"v", "layout is for topology views"},
		{"a chained layout", map[string]string{
			"model.yaml": phasedModel, "views/map.yaml": topo, "layouts/map.yaml": phasedLayout,
			"views/mid.yaml": topo + "layout: map\n", "views/v.yaml": topo + "layout: mid\n"},
			"v", `layout "mid" shares a layout itself`},
		{"layout and an own layout file", map[string]string{
			"model.yaml": phasedModel, "views/map.yaml": topo, "layouts/map.yaml": phasedLayout,
			"views/v.yaml": topo + "layout: map\n", "layouts/v.yaml": phasedLayout},
			"v", "has both layout: map and its own layouts/v.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			findings := model.Check(files(t, tt.fs))

			var hit bool
			for _, f := range findings {
				hit = hit || (f.ID == tt.wantID && strings.Contains(f.Msg, tt.inMsg))
			}
			assert.True(t, hit, "want %s: %q in %v", tt.wantID, tt.inMsg, findings)
		})
	}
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

	t.Run("a highlight with nothing alive at the phase is an error, not a silent undim", func(t *testing.T) {
		t.Parallel()
		s := system(t, phasedModel, viewHead+"type: topology\nhighlight: [new]\n", phasedLayout)
		_, err := s.AtPhase("v", "S0")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "highlights nothing at phase S0")
		p, err := s.AtPhase("v", "S2")
		require.NoError(t, err)
		assert.Equal(t, []string{"new"}, p.Views["v"].Highlight)
	})

	t.Run("an unknown phase lists the phases", func(t *testing.T) {
		t.Parallel()
		_, err := plain.AtPhase("v", "S9")
		require.Error(t, err)
		assert.Contains(t, err.Error(), `phase "S9" is not one of S0, S1, S2`)
	})
}

// genItem is one generated element, connection or reference with the life the generator
// gave it, the oracle the property test checks the projection against.
type genItem struct {
	id, kind     string
	since, until int
}

// randomModel builds a valid phased model: one zone without bounds holding elements with
// random bounds, a connection between neighbours that share a phase (life inherited from
// the ends) and a reference beside it with its own bounds inside that overlap.
func randomModel(r *rand.Rand) (model, layout string, n int, items []genItem) {
	n = 2 + r.Intn(4)
	phases := make([]string, n)
	for i := range phases {
		phases[i] = fmt.Sprintf("P%d", i)
	}
	bounds := func(b *strings.Builder, s, u int) {
		if s > 0 {
			fmt.Fprintf(b, ", since: %s", phases[s])
		}
		if u < n {
			fmt.Fprintf(b, ", until: %s", phases[u])
		}
	}
	var b, lay strings.Builder
	// The zone is bounded half the time; children without bounds then inherit its life,
	// and children with bounds are drawn inside it.
	zs, zu := 0, n
	if r.Intn(2) == 0 {
		zs = r.Intn(n)
		zu = zs + 1 + r.Intn(n-zs)
	}
	fmt.Fprintf(&b, "%sphases: [%s]\nelements:\n  - {id: zz, kind: region, title: Z", modelHead, strings.Join(phases, ", "))
	bounds(&b, zs, zu)
	b.WriteString("}\n")
	lay.WriteString(layoutHead + "canvas: {width: 4200, height: 600}\nelements:\n  zz: {x: 0, y: 0, w: 4100, h: 500}\n")
	var els []genItem
	k := 3 + r.Intn(6)
	for i := 0; i < k; i++ {
		e := genItem{fmt.Sprintf("e%d", i), "element", zs, zu}
		fmt.Fprintf(&b, "  - {id: %s, kind: backend, parent: zz, title: E%d", e.id, i)
		if r.Intn(3) > 0 { // own bounds inside the zone's life
			e.since = zs + r.Intn(zu-zs)
			e.until = e.since + 1 + r.Intn(zu-e.since)
			bounds(&b, e.since, e.until)
		}
		els = append(els, e)
		b.WriteString("}\n")
		fmt.Fprintf(&lay, "  %s: {x: %d, y: 100, w: 160, h: 80}\n", e.id, 40+i*300)
	}
	items = append(items, genItem{"zz", "element", zs, zu})
	items = append(items, els...)
	var conns, refs, edges strings.Builder
	for i := 0; i+1 < len(els); i++ {
		a, c := els[i], els[i+1]
		s, u := max(a.since, c.since), min(a.until, c.until)
		if s >= u {
			continue
		}
		id := fmt.Sprintf("c%d", i)
		fmt.Fprintf(&conns, "  - {id: %s, from: %s, to: %s, kind: flow}\n", id, a.id, c.id)
		fmt.Fprintf(&edges, "  %s: {from: %s.right, to: %s.left}\n", id, a.id, c.id)
		items = append(items, genItem{id, "connection", s, u})
		rs := s + r.Intn(u-s)
		ru := rs + 1 + r.Intn(u-rs)
		rid := fmt.Sprintf("r%d", i)
		fmt.Fprintf(&refs, "  - {id: %s, from: %s, to: %s, kind: reads", rid, a.id, c.id)
		bounds(&refs, rs, ru)
		refs.WriteString("}\n")
		fmt.Fprintf(&edges, "  %s: {from: %s.bottom, to: %s.bottom, waypoints: [[%d, 300], [%d, 300]]}\n", rid, a.id, c.id, 120+i*300, 120+(i+1)*300)
		items = append(items, genItem{rid, "reference", rs, ru})
	}
	b.WriteString("connections:\n" + conns.String() + "references:\n" + refs.String())
	lay.WriteString("edges:\n" + edges.String())
	return b.String(), lay.String(), n, items
}

func TestAtPhase_Property(t *testing.T) {
	t.Parallel()
	cfg := &quick.Config{MaxCount: 200}
	prop := func(seed int64) bool {
		r := rand.New(rand.NewSource(seed))
		m, l, n, items := randomModel(r)
		for _, diff := range []bool{false, true} {
			state := ""
			if diff {
				state = "state: diff\n"
			}
			s := system(t, m, viewHead+"type: topology\n"+state, l)
			if f := model.Check(s); len(f) > 0 {
				t.Logf("seed %d: full model does not check: %v", seed, f)
				return false
			}
			for i := 0; i < n; i++ {
				p, err := s.AtPhase("v", fmt.Sprintf("P%d", i))
				if err != nil || len(model.Check(p)) > 0 {
					t.Logf("seed %d phase %d: %v %v", seed, i, err, model.Check(p))
					return false
				}
				got := map[string]string{}
				for _, e := range p.Model.Elements {
					got[e.ID] = e.Status
				}
				for _, c := range p.Model.Connections {
					got[c.ID] = c.Status
					// Property 1: every drawn edge has both ends drawn.
					if _, ok := got[c.From]; !ok {
						return false
					}
					if _, ok := got[c.To]; !ok {
						return false
					}
				}
				for _, rf := range p.Model.References {
					got[rf.ID] = rf.Status
					if _, ok := got[rf.From]; !ok {
						return false
					}
					if _, ok := got[rf.To]; !ok {
						return false
					}
				}
				// Property 2, against the generator's lives: drawn exactly when the item
				// lives at i (or, in a diff, ended at i); added exactly when it starts at
				// i > 0, removed exactly when it ends at i.
				for _, it := range items {
					lives := it.since <= i && i < it.until
					ended := diff && it.until == i
					want, drawn := "", lives || ended
					switch {
					case diff && lives && it.since == i && i > 0:
						want = "planned"
					case ended:
						want = "deprecated"
					}
					st, ok := got[it.id]
					if ok != drawn || (ok && st != want) {
						t.Logf("seed %d phase %d diff %v: %s %s life [%d,%d) drawn=%v status=%q, want drawn=%v status=%q",
							seed, i, diff, it.kind, it.id, it.since, it.until, ok, st, drawn, want)
						return false
					}
				}
			}
		}
		return true
	}
	require.NoError(t, quick.Check(prop, cfg))
}

func TestLives_BoundedZoneIsInherited(t *testing.T) {
	t.Parallel()
	m := modelHead + `phases: [S0, S1, S2]
elements:
  - {id: z, kind: region, title: Z, until: S2}
  - {id: sz, kind: group, parent: z, title: SZ}
  - {id: a, kind: backend, parent: sz, title: A}
  - {id: b, kind: backend, parent: z, title: B, since: S1}
`
	lay := layoutHead + `canvas: {width: 900, height: 400}
elements:
  z: {x: 0, y: 0, w: 860, h: 300}
  sz: {x: 20, y: 20, w: 400, h: 200}
  a: {x: 20, y: 40, w: 160, h: 80}
  b: {x: 500, y: 40, w: 160, h: 80}
`
	s := system(t, m, viewHead+"type: topology\n", lay)
	require.Empty(t, model.Check(s))

	elements, _ := s.Model.Lives()

	assert.Equal(t, model.Life{0, 2}, elements["sz"], "a nested zone takes its parent's life")
	assert.Equal(t, model.Life{0, 2}, elements["a"], "and so do its children")
	assert.Equal(t, model.Life{1, 2}, elements["b"], "an own since keeps the parent's until")
	p, err := s.AtPhase("v", "S2")
	require.NoError(t, err)
	assert.Empty(t, p.Model.Elements, "everything in z is gone at S2")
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
