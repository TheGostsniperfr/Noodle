# Tasks 011 · Phases

Plan: [`plan.md`](plan.md). One task per commit; each ends with `make check` green.

## Wave 1

- [ ] **T01** Contract: `phases`, `since`, `until`, view `phase` and `layout` in the model types and schemas; check rules for bounds, inheritance, shared layouts and unknown phases (FR-001, FR-002, FR-003, FR-006, FR-008). Flip **PH-01** after `make evaluate FEATURE=PH-01`.
- [ ] **T02** Projection `AtPhase` with layout pruning, plain and diff (FR-004, FR-005, FR-007, FR-009), property tests. Flip **PH-02**.

## Wave 2

- [ ] **T03** CLI `-phase`, resolver through `LayoutOf` (FR-004, FR-006, FR-008). Flip **PH-03**.
- [ ] **T04** `examples/phases`, `make examples` at every phase, skill reference and CLI doc (FR-010). Flip **PH-04**.

## Convergence
