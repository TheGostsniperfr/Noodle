---
status: proposed
date: 2026-12-16
deciders: [Brian Perret]
supersedes: []
extends: [ADR-0008, ADR-0014, ADR-0021]
specs: [011]
constitution: [C01, C04, C06, C11]
---

# ADR-0031 · A model can declare phases; a topology view is drawn at one phase on a shared layout

## Context and problem

A transformation is shown as a few stable states on the same background (spec 011).
ADR-0008 and ADR-0021 give one step: `planned` and `deprecated`, drawn hatched or as a
diff. A three-step roadmap needs to say *when* each item lives, and the states must share
one layout, which ADR-0021 named as the open problem. Brian asked for it on 2026-12-16,
which pulls a slice of phase 5 forward (C11).

## Decision drivers

- C01: one model for every state, never a copy per state.
- C04: each state is linted as drawn; a box absent from a state cannot fail it.
- C06: additive `v1alpha1` fields only, no version bump.
- Reuse ADR-0021's diff code: the eye already knows added and removed.

## Considered options

1. **One model copy per state**, as today: no change to noodle, four models to keep in sync.
2. **Phase bounds on items (`phases`, `since`, `until`), a view drawn at one phase, layouts shareable with `layout: <view>`**.
3. **A list of phases per item** (`phases: [S1, S2]`): flexible but an item could vanish and return, which no roadmap means, and every new phase edits every item.
4. **Reuse `target` as the phase** (`planned` + `target: S2`): one bound only, so nothing can leave at S2 and come at S1.

## Decision outcome

Chosen: **option 2**, because it keeps one model (C01), says both ends of a life with two
fields, and reduces to ADR-0021 at each phase.

- `phases` is an ordered list in the model. `since` is included and defaults to the first
  phase; `until` is excluded and defaults to none. A replacement reads `until: S2` on the
  old item and `since: S2` on the new one.
- An edge without bounds lives while both ends live (as ADR-0021 inherits status). Bounds
  outside an end's life, or an element's outside its parent zone's, are check findings.
- In a phased model, no element, connection, reference or route sets `status` or
  `target`: the projection computes them per phase. Offerings, memberships and grants keep
  their ADR-0013 and ADR-0019 statuses.
- An element or zone without a bound takes its parent zone's, as status does in ADR-0008;
  a top-level zone without bounds lives always. A zone whose children have all ended is
  still drawn, empty, until it gets an `until` of its own. Emptying it silently would hide a
  perimeter that still exists.
- A `highlight` with nothing alive at the phase is an error, like an emptied `include`,
  rather than a view drawn with nothing dimmed.
- A view is drawn at a phase with its `phase` field or the `-phase` flag, which wins.
  Without a phase, a phased model draws every item, unmarked: the design canvas.
- At a phase, absent items are dropped from the model and from the layout before the
  check and the lint; present items carry no status. With `state: diff`, items starting at
  that phase are `planned` (target: the phase), items ending at it are kept and
  `deprecated`, the rest unchanged: ADR-0021 draws them.
- `layout: <view id>` lets a topology view use another view's layout file, so the plain
  and the diff view of a roadmap share one background.

### Consequences

- Good: a roadmap is one model, one layout, and a render loop over phases.
- Good: `layout:` also dedupes the three layout copies of `examples/topology-diff` (left
  for a later change).
- Bad: a layout must hold every box of every phase, so a crowded state is designed on the
  full canvas; FR-009 makes that canvas visible.
- Bad: two ways to say "not built yet" (`planned` and `since`); the check forbids mixing
  them on one item.

### Confirmation

Check findings for every rule above (`internal/model` tests), a property test that every
phase of a valid model projects to a model that checks, and `make examples` rendering
`examples/phases` at every phase.

## Pros and cons of the options

### Option 1

- Good: nothing to build.
- Bad: breaks C01; a change to one box is four edits.

### Option 2

- Good: one model, reuses ADR-0021, additive contract.
- Bad: the shared layout must fit the largest state.

### Option 3

- Good: any pattern of presence.
- Bad: gaps no one means; every new phase edits every item.

### Option 4

- Good: no new field.
- Bad: cannot express a life that ends, or more than one step.
