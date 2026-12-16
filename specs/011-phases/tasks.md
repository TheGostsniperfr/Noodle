# Tasks 011 · Phases

Plan: [`plan.md`](plan.md). One task per commit; each ends with `make check` green.

## Wave 1

- [x] **T01** Contract: `phases`, `since`, `until`, view `phase` and `layout` in the model types and schemas; check rules for bounds, inheritance, shared layouts and unknown phases (FR-001, FR-002, FR-003, FR-006, FR-008). Flip **PH-01** after `make evaluate FEATURE=PH-01`.
- [x] **T02** Projection `AtPhase` with layout pruning, plain and diff (FR-004, FR-005, FR-007, FR-009), property tests. Flip **PH-02**.

## Wave 2

- [x] **T03** CLI `-phase`, resolver through `LayoutOf` (FR-004, FR-006, FR-008). Flip **PH-03**.
- [x] **T04** `examples/phases`, `make examples` at every phase, skill reference and CLI doc (FR-010). Flip **PH-04**.

## Convergence

From the evaluation of 2026-12-16 (PH-01, PH-02, PH-04 NEEDS_WORK; PH-03 PASS).

- [x] **T05** A failing case for every check rule: FR-008 non-topology view (message lists the phases), FR-006 missing source layout, `layout:` on a non-topology view, chained `layout:`, own file too, FR-003 on references and routes (PH-01).
- [x] **T06** Property 2 checked against the generator's lives, with a zone, references with their own bounds, plain and diff; a projection that ignores phases now fails it (PH-02).
- [x] **T07** An emptied `highlight` is an error; FR-002 and ADR-0031 aligned on the status rule; empty zones decided in ADR-0031; plan updated (PH-01, PH-02).
- [x] **T08** `make examples` fails on any failing phase render; diff rendered at S1 and S2 only; spec scenarios match the three-phase example (PH-04). Draw.io PNGs of `examples/phases` remain for Brian (no draw.io in the agent's sandbox): follow-up in `contract.md`.
- [x] **T09** Zone-inherited life stated in FR-001 and ADR-0031, tested with a bounded zone and a nested unbounded zone, and in the property generator; property 1 covers references (round-2 findings).
