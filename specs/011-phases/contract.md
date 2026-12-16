# Contract 011 · Phases

- Agreed: 2026-12-16 · implementer claude-opus-5-5 · evaluator: independent read-only agent

## PH-01 · Phases, bounds and shared layouts are part of the v1alpha1 contract and checked

| # | Criterion | Verified by | Threshold |
|---|---|---|---|
| 1 | Each finding of FR-002, FR-003, FR-006, FR-008 has a failing case | `go test ./internal/model/ -run 'TestCheck_Phases' -v` | one subtest per rule, all PASS, each asserting the finding text |
| 2 | A valid phased model checks clean | same run | a subtest with zero findings |
| 3 | Schemas accept the fields | `go test ./schemas/... ./internal/model/ -run Schema` or the existing schema test | exit 0 |

## PH-02 · A model projects to any phase, plain or diff

| # | Criterion | Verified by | Threshold |
|---|---|---|---|
| 1 | Plain and diff projections keep exactly the items of FR-004 and FR-005, with statuses | `go test ./internal/model/ -run TestAtPhase -v` | table cases for first, middle and last phase, all PASS |
| 2 | Both properties of the spec hold | `go test ./internal/model/ -run TestAtPhase_Property -v` | PASS with at least 200 generated models |
| 3 | Tests fail when the projection keeps everything | replace the filter with `true`, run the tests | at least one test fails |

## PH-03 · The CLI renders a view at a phase, sharing a layout

| # | Criterion | Verified by | Threshold |
|---|---|---|---|
| 1 | `-phase` drops absent boxes from the output | `go test ./cmd/noodle/ -run TestRender_Phase -v` | PASS, asserting absent and present ids in the draw.io XML |
| 2 | Unknown phase fails with the list | same | error text contains every declared phase |
| 3 | A view with `layout: map` renders with map's boxes | same | PASS |

## PH-04 · The example, docs and CI cover phases

| # | Criterion | Verified by | Threshold |
|---|---|---|---|
| 1 | `make examples` renders `examples/phases` at S0–S3 and the diff at S1–S3 | `make examples` | exit 0, seven renders of the example in the log |
| 2 | The reference documents every new field and flag | `grep -c 'since\|until\|phases\|layout:\|-phase' skills/noodle-diagram/reference.md` | every term present |
| 3 | PNGs looked at | `examples/phases/*.png` | one per phase, boxes at the same place across phases |

## Amendments after evaluation (2026-12-16)

- PH-04 #1 reads: `make examples` renders `examples/phases` without a phase, at S0, S1 and
  S2, and the diff at S1 and S2; a failing render fails the target (checked by renaming a
  phase in a copy). The example has three phases, so "S0–S3" was a drafting error.
- PH-04 #3 follow-up, not blocking the code: Brian renders `map` at S0–S2 and `map-diff` at
  S1–S2 with draw.io and commits the PNGs in `examples/phases/`. Until then the evidence
  shows the mxgraph renders in `specs/011-phases/evidence/img/`.
