package model

import (
	"fmt"
	"strings"
)

// Life is the span of phases an item lives in, as indexes into Model.Phases: from Since
// included to Until excluded (ADR-0031). A model without phases has one implicit phase.
type Life struct{ Since, Until int }

func (l Life) At(i int) bool { return l.Since <= i && i < l.Until }
func (l Life) Empty() bool   { return l.Since >= l.Until }

// PhaseIndex returns the position of a phase, or -1.
func (m *Model) PhaseIndex(p string) int {
	for i, q := range m.Phases {
		if q == p {
			return i
		}
	}
	return -1
}

func (m *Model) bound(p string, absent int) int {
	if p == "" {
		return absent
	}
	if i := m.PhaseIndex(p); i >= 0 {
		return i
	}
	return absent
}

// Lives computes the life of every element and edge: an element's own bounds, else its
// parent zone's; an edge's own bounds, else the overlap of its ends' lives. Unknown
// phase names fall back to the default; Check reports them.
func (m *Model) Lives() (elements, edges map[string]Life) {
	n := len(m.Phases)
	if n == 0 {
		n = 1
	}
	byID := map[string]Element{}
	for _, e := range m.Elements {
		byID[e.ID] = e
	}
	elements = map[string]Life{}
	var life func(id string, seen map[string]bool) Life
	life = func(id string, seen map[string]bool) Life {
		if l, ok := elements[id]; ok {
			return l
		}
		e := byID[id]
		parent := Life{0, n}
		if e.Parent != "" && !seen[e.Parent] {
			seen[e.Parent] = true
			parent = life(e.Parent, seen)
		}
		l := Life{m.bound(e.Since, parent.Since), m.bound(e.Until, parent.Until)}
		elements[id] = l
		return l
	}
	for _, e := range m.Elements {
		life(e.ID, map[string]bool{e.ID: true})
	}
	edges = map[string]Life{}
	edge := func(id, from, to, since, until string) {
		f, t := elements[from], elements[to]
		edges[id] = Life{m.bound(since, max(f.Since, t.Since)), m.bound(until, min(f.Until, t.Until))}
	}
	for _, c := range m.Connections {
		edge(c.ID, c.From, c.To, c.Since, c.Until)
	}
	for _, r := range m.References {
		edge(r.ID, r.From, r.To, r.Since, r.Until)
	}
	for _, r := range m.Routes {
		edge(r.ID, r.From, r.To, r.Since, r.Until)
	}
	return elements, edges
}

// checkPhases enforces ADR-0031 on the model: phases unique, bounds name phases in
// order, no status in a phased model, an element inside its parent's life and an edge
// inside its ends'.
func (c *checker) checkPhases(file string) {
	m := c.s.Model
	seen := map[string]bool{}
	for _, p := range m.Phases {
		if p == "" || seen[p] {
			c.errf(file, "phases", "phase %q is empty or repeated", p)
		}
		seen[p] = true
	}
	phased := len(m.Phases) > 0
	elements, edges := m.Lives()
	item := func(id, since, until, status, target string) {
		for _, b := range [][2]string{{"since", since}, {"until", until}} {
			if b[1] == "" {
				continue
			}
			if !phased {
				c.errf(file, id, "%s needs phases declared in the model (ADR-0031)", b[0])
			} else if m.PhaseIndex(b[1]) < 0 {
				c.errf(file, id, "%s %q is not a phase, want one of %s", b[0], b[1], strings.Join(m.Phases, ", "))
			}
		}
		if phased && since != "" && until != "" && m.PhaseIndex(since) >= 0 && m.PhaseIndex(until) >= 0 && m.PhaseIndex(until) <= m.PhaseIndex(since) {
			c.errf(file, id, "until %q must come after since %q", until, since)
		}
		if phased && (status != "" || target != "") {
			c.errf(file, id, "status and target are computed per phase in a phased model; use since and until (ADR-0031)")
		}
	}
	inside := func(id string, l, outer Life, what string) {
		if l.Empty() || l.Since < outer.Since || l.Until > outer.Until {
			c.errf(file, id, "lives outside %s (ADR-0031)", what)
		}
	}
	byID := map[string]Element{}
	for _, e := range m.Elements {
		byID[e.ID] = e
	}
	for _, e := range m.Elements {
		item(e.ID, e.Since, e.Until, e.Status, e.Target)
		if p, ok := byID[e.Parent]; ok && phased {
			inside(e.ID, elements[e.ID], elements[p.ID], fmt.Sprintf("its parent zone %s", p.ID))
		}
	}
	edge := func(id, from, to, since, until, status, target string) {
		item(id, since, until, status, target)
		if !phased {
			return
		}
		f, t := elements[from], elements[to]
		both := Life{max(f.Since, t.Since), min(f.Until, t.Until)}
		if both.Empty() {
			c.errf(file, id, "its ends %s and %s never live in the same phase (ADR-0031)", from, to)
			return
		}
		inside(id, edges[id], both, fmt.Sprintf("the life of its ends %s and %s", from, to))
	}
	for _, cn := range m.Connections {
		edge(cn.ID, cn.From, cn.To, cn.Since, cn.Until, cn.Status, cn.Target)
	}
	for _, r := range m.References {
		edge(r.ID, r.From, r.To, r.Since, r.Until, r.Status, r.Target)
	}
	for _, r := range m.Routes {
		edge(r.ID, r.From, r.To, r.Since, r.Until, r.Status, r.Target)
	}
}

// checkViewPhase enforces the view side of ADR-0031: a phase names a declared phase of a
// phased model and is drawn by a topology view; layout names another topology view that
// has its own layout file, and the view then has none.
func (c *checker) checkViewPhase(file string, v *View) {
	if v.Phase != "" {
		if err := c.s.PhaseError(v, v.Phase); err != nil {
			c.errf(file, v.ID, "%v", err)
		}
	}
	if v.Layout == "" {
		return
	}
	src, ok := c.s.Views[v.Layout]
	switch {
	case v.Type != "topology":
		c.errf(file, v.ID, "layout is for topology views (ADR-0031)")
	case v.Layout == v.ID:
		c.errf(file, v.ID, "layout names the view itself")
	case !ok || src.Type != "topology":
		c.errf(file, v.ID, "layout %q is not a topology view", v.Layout)
	case src.Layout != "":
		c.errf(file, v.ID, "layout %q shares a layout itself; name the view that owns the file", v.Layout)
	default:
		if l, own := c.s.Layouts[v.ID]; own && l.SharedFrom == "" {
			c.errf(file, v.ID, "has both layout: %s and its own layouts/%s.yaml", v.Layout, v.ID)
		} else if _, has := c.s.Layouts[v.Layout]; !has {
			c.errf(file, v.ID, "layout %q has no layouts/%s.yaml", v.Layout, v.Layout)
		}
	}
}

// PhaseError says why a view cannot be drawn at phase p, or nil (FR-008).
func (s *System) PhaseError(v *View, p string) error {
	ph := s.Model.Phases
	switch {
	case v.Type != "topology":
		return fmt.Errorf("phase is for topology views, %s is a %s view (ADR-0031); phases: %s", v.ID, v.Type, strings.Join(ph, ", "))
	case len(ph) == 0:
		return fmt.Errorf("phase %q asked of a model that declares no phases (ADR-0031)", p)
	case s.Model.PhaseIndex(p) < 0:
		return fmt.Errorf("phase %q is not one of %s", p, strings.Join(ph, ", "))
	}
	return nil
}

// AtPhase returns the system as drawn by view viewID at phase p (ADR-0031): the model
// holds what lives at p and, when the view is a diff, what ends at p; statuses say added
// and removed in a diff and nothing otherwise. The system has that one view, with its
// layout pruned of what is not drawn, so Check, the resolver and the lint run on it
// unchanged. An empty p means the view's own phase; with neither, s is returned as is.
func (s *System) AtPhase(viewID, p string) (*System, error) {
	v, ok := s.Views[viewID]
	if !ok {
		return nil, fmt.Errorf("AtPhase: no view %q", viewID)
	}
	if p == "" {
		p = v.Phase
	}
	if p == "" {
		return s, nil
	}
	if err := s.PhaseError(v, p); err != nil {
		return nil, fmt.Errorf("AtPhase: %w", err)
	}
	m := s.Model
	i := m.PhaseIndex(p)
	diff := v.State == "diff"
	elements, edges := m.Lives()
	// keep says whether an item is drawn at p, and with which status.
	keep := func(l Life) (bool, string, string) {
		switch {
		case diff && l.At(i) && l.Since == i && i > 0:
			return true, "planned", p
		case diff && l.At(i-1) && !l.At(i):
			return true, "deprecated", ""
		case l.At(i):
			return true, "", ""
		}
		return false, "", ""
	}
	out := *m
	out.Phases = nil
	out.Elements, out.Connections, out.References, out.Routes = nil, nil, nil, nil
	kept := map[string]bool{}
	for _, e := range m.Elements {
		if ok, st, tg := keep(elements[e.ID]); ok {
			e.Status, e.Target, e.Since, e.Until = st, tg, "", ""
			out.Elements = append(out.Elements, e)
			kept[e.ID] = true
		}
	}
	edgeOK := func(id, from, to string) (bool, string, string) {
		ok, st, tg := keep(edges[id])
		return ok && kept[from] && kept[to], st, tg
	}
	for _, c := range m.Connections {
		if ok, st, tg := edgeOK(c.ID, c.From, c.To); ok {
			c.Status, c.Target, c.Since, c.Until = st, tg, "", ""
			c.EnforcedBy = filterIDs(c.EnforcedBy, kept)
			out.Connections = append(out.Connections, c)
			kept[c.ID] = true
		}
	}
	for _, r := range m.References {
		if ok, st, tg := edgeOK(r.ID, r.From, r.To); ok {
			r.Status, r.Target, r.Since, r.Until = st, tg, "", ""
			out.References = append(out.References, r)
			kept[r.ID] = true
		}
	}
	for _, r := range m.Routes {
		if ok, st, tg := edgeOK(r.ID, r.From, r.To); ok {
			r.Status, r.Target, r.Since, r.Until = st, tg, "", ""
			out.Routes = append(out.Routes, r)
			kept[r.ID] = true
		}
	}
	out.Annotations = nil
	for _, a := range m.Annotations {
		if a.Targets = filterIDs(a.Targets, kept); len(a.Targets) > 0 {
			out.Annotations = append(out.Annotations, a)
			kept[a.ID] = true
		}
	}
	out.Offerings = nil
	for _, o := range m.Offerings {
		o.BackedBy = filterIDs(o.BackedBy, kept)
		out.Offerings = append(out.Offerings, o)
	}
	out.Memberships, out.Grants = nil, nil
	for _, ms := range m.Memberships {
		if kept[ms.Subject] && kept[ms.Group] {
			out.Memberships = append(out.Memberships, ms)
		}
	}
	for _, g := range m.Grants {
		if kept[g.Subject] && kept[g.Resource] {
			g.Via = filterIDs(g.Via, kept)
			out.Grants = append(out.Grants, g)
		}
	}
	nv := *v
	nv.Phase, nv.Layout = "", ""
	if nv.Subtitle == "" {
		nv.Subtitle = "Phase " + p
	} else {
		nv.Subtitle += " · phase " + p
	}
	nv.Include = filterPatterns(v.Include, kept)
	if len(v.Include) > 0 && len(nv.Include) == 0 {
		return nil, fmt.Errorf("AtPhase: view %s draws nothing at phase %s: none of its include lives there", viewID, p)
	}
	nv.Highlight = filterPatterns(v.Highlight, kept)
	if len(v.Highlight) > 0 && len(nv.Highlight) == 0 {
		return nil, fmt.Errorf("AtPhase: view %s highlights nothing at phase %s: none of its highlight lives there (ADR-0022, ADR-0031)", viewID, p)
	}
	nv.Background = filterIDs(v.Background, kept)
	nv.Steps = nil
	for _, st := range v.Steps {
		if kept[st.Connection] {
			nv.Steps = append(nv.Steps, st)
		}
	}
	nv.Labels = map[string]string{}
	for k, t := range v.Labels {
		if kept[k] {
			nv.Labels[k] = t
		}
	}
	nv.HiddenAnnotations = map[string]string{}
	for k, t := range v.HiddenAnnotations {
		if kept[k] {
			nv.HiddenAnnotations[k] = t
		}
	}
	ns := &System{Dir: s.Dir, Model: &out, Views: map[string]*View{viewID: &nv}, Layouts: map[string]*Layout{}, Fragments: s.Fragments}
	if l, ok := s.Layouts[viewID]; ok {
		nl := *l
		nl.SharedFrom = ""
		nl.Elements = map[string]Box{}
		for id, b := range l.Elements {
			if kept[id] {
				nl.Elements[id] = b
			}
		}
		nl.Edges = map[string]EdgeRoute{}
		for id, r := range l.Edges {
			if kept[id] {
				nl.Edges[id] = r
			}
		}
		ns.Layouts[viewID] = &nl
	}
	return ns, nil
}

func filterIDs(ids []string, kept map[string]bool) []string {
	var out []string
	for _, id := range ids {
		if kept[id] {
			out = append(out, id)
		}
	}
	return out
}

// filterPatterns keeps ids and zone/** patterns whose root is drawn.
func filterPatterns(ps []string, kept map[string]bool) []string {
	var out []string
	for _, p := range ps {
		if kept[strings.TrimSuffix(p, "/**")] {
			out = append(out, p)
		}
	}
	return out
}
