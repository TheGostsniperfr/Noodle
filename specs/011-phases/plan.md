# Plan 011 · Phases

Spec: [`spec.md`](spec.md). Decisions: ADR-0031.

## Approach

Phases are a **projection** applied before the existing pipeline. `model.(*System).AtPhase(view, phase)`
returns a new System whose model holds only what lives at the phase (plus, in a diff, what
ends there), with statuses set per ADR-0031, and whose layouts are pruned of absent
elements and edges. The existing check, resolver, lint and renderer then run unchanged on
the projection. Shared layouts are resolved once at load: a view with `layout: X` reads
`Layouts[X]`.

```
model.yaml ─┐                        ┌─ Check(full)  (layout covers every phase)
views/      ├─ LoadSystem ─ System ──┤
layouts/  ──┘                        └─ AtPhase(v,P) ─ Check(projection) ─ resolve ─ lint ─ render
```

Contracts read and written: `model.yaml` (`phases`, `since`, `until`), views (`phase`,
`layout`), the JSON schemas in `schemas/v1alpha1` (C06, additive).

## Packages

| Package | Change |
|---|---|
| `internal/model` | fields; `Lives`, `AtPhase`, `shareLayouts` at load; check rules FR-002, FR-003, FR-006, FR-008 |
| `internal/resolve` | unchanged: it reads `Layouts[view]`, filled by `shareLayouts` |
| `cmd/noodle` | `-phase` flag; project before check of the view, lint and render |
| `schemas/v1alpha1` | the new fields |
| `skills/noodle-diagram` | reference: phases, since, until, view phase and layout |
| `examples/phases` | a small IT landscape migrating in four phases, plain and diff views |
| `Makefile` | render the example at every phase |

## Alternatives set aside

Teaching the resolver about phases (every function would branch on the phase; the
projection keeps them unaware). Dropping layout entries in the checker only (the resolver
would still meet them).

## Risks

| Risk | Mitigation |
|---|---|
| A diff keeps removed items whose ends are gone | edges are kept in a diff when both ends are drawn in it; property test |
| `-phase` on a view that cannot take it | FR-008 error before any rendering |
