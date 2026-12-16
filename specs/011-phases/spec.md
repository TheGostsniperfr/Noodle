# Spec 011 · Phases: one map, several stable states

- Status: **Done** (visual review by Brian pending, contract follow-up)
- Mode: **full**
- Phase: 5b, a slice of phase 5 (proposals and diffs) pulled forward with Brian's agreement (2026-12-16, ADR-0031), asked by the first transformation roadmap drawn with noodle (C11)
- Issue: to open · Backlog: B-to-assign
- Decisions it builds on: ADR-0002, ADR-0007, ADR-0008, ADR-0014, ADR-0021, ADR-0031
- Invariants it touches: C01, C04, C05, C06, C13

## Why

An architecture is rarely changed in one step. A transformation programme (an IT
landscape moving from three ERPs to one, a platform migrating cluster by cluster) is
explained as a few **stable states** drawn on **the same background**: the reader pages
through them and sees boxes appear and disappear in place. Architects call these
plateaus (TOGAF transition architectures).

noodle has one before/after: `status: planned|deprecated` and `state: diff` (ADR-0021).
It cannot say "exists from S1 to S2", and ADR-0021 left `current`/`target` out of
topology views because "dropping elements also drops their layout, which is a separate
problem". Today the only way is one model copy per state, which breaks C01: the same
system described four times drifts by the second review.

Evidence: the UBSI integration project (3-Istor/ubsi-integration) needs the existing
landscape, two intermediate states and the target of a B2B commerce IT on one map, with
33 flows that each live in some states.

## User scenarios

**Architect drawing a transformation roadmap.** Declares `phases: [S0, S1, S2, S3]` in
`model.yaml`; marks each element and connection that does not live in every phase with
`since` and `until`; draws one view `map` and one layout holding every box. Renders
`noodle render sys -view map -phase S1`, then S2, S3: each PNG shows only what exists in
that state, every box at the same place. Adds a view `map-diff` with `layout: map` and
`state: diff`; `-phase S2` shows what S2 adds and removes over S1, the rest dimmed.

**Reviewer.** Opens the PR: one model change (`until: S2` on the legacy CRM) moves the
CRM out of every later state at once, and the four renders in the PR show it.

## Requirements

- **FR-001** THE SYSTEM SHALL accept an optional ordered list `phases` of unique ids in
  the model, and optional `since` and `until` phase ids on elements, connections,
  references and routes; an item lives in every phase from `since` (included) to `until`
  (excluded). An element without a bound takes its parent zone's (nested zones included),
  else the first phase and none; an edge without a bound takes the overlap of its ends'.
  *Scenario:* WHEN a model declares `phases: [S0, S1]` and an element `until: S1` THEN
  `noodle render` checks it with no finding.
- **FR-002** IF `since` or `until` names no declared phase, or `until` is not after
  `since`, or they are set on a model without `phases`, or an element, connection,
  reference or route of a phased model sets `status` or `target` THEN THE SYSTEM SHALL
  report a check finding naming the item. (Convergence, 2026-12-16: the rule covers every
  drawn item of a phased model, not only bounded ones, because the projection computes
  every status; offerings, memberships and grants keep ADR-0019's statuses.)
  *Scenario:* WHEN an element has `since: S9` THEN check reports `model.yaml: <id>: since
  "S9" is not a phase`.
- **FR-003** THE SYSTEM SHALL make a connection, reference or route without its own
  bounds live while both its ends live, and IF an edge's own bounds reach outside the
  life of either end, or an element's outside its parent zone's, THEN report a finding.
  *Scenario:* WHEN a connection `since: S0` ends on an element `since: S2` THEN check
  reports that the connection outlives its end.
- **FR-004** WHEN a topology view is rendered at a phase (view field `phase`, or the
  `-phase` flag, which wins) THE SYSTEM SHALL draw only the elements and edges that live
  in that phase, at their layout positions, with no planned or deprecated marking from
  the phases.
  *Scenario:* WHEN `examples/phases` is rendered `-phase S0` THEN the target-only boxes
  are absent from the draw.io file and the legacy boxes are present.
- **FR-005** WHEN a view with `state: diff` is rendered at a phase P THE SYSTEM SHALL
  draw as added what starts at P, as removed what ends at P (it lived in the phase before
  P), and the rest as unchanged, with the code of ADR-0021; at the first phase nothing is
  removed.
  *Scenario:* WHEN `map-diff` is rendered `-phase S2` THEN the boxes with `since: S2` have
  the added frame and those with `until: S2` the removed frame.
- **FR-006** THE SYSTEM SHALL let a topology view name another topology view's layout
  with `layout: <view id>`, and IF that view or its layout does not exist, or the view
  also has its own layout file, THEN report a finding.
  *Scenario:* WHEN `map-diff` has `layout: map` and no `layouts/map-diff.yaml` THEN it
  renders with the boxes of `layouts/map.yaml`.
- **FR-007** THE SYSTEM SHALL check a layout once against every element the view can
  show in any phase, and lint each phase's drawing on its own, so a box absent from a
  phase never fails that phase.
  *Scenario:* WHEN a phase lacks an element whose layout entry exists THEN that phase
  renders with no "unknown element" finding and the lint runs on what is drawn.
- **FR-008** IF the phase asked for (view or flag) is not declared, or is asked of a view
  that is not a topology view, or of a model without phases THEN THE SYSTEM SHALL fail
  with a message listing the declared phases.
  *Scenario:* WHEN `examples/phases` (S0, S1, S2) is rendered `-phase S9` THEN the command
  exits 1 with `phase "S9" is not one of S0, S1, S2`.
- **FR-009** WHILE no phase is asked for, THE SYSTEM SHALL draw a phased model as it does
  today, every item present, so the layout of all phases can be designed on one canvas.
  *Scenario:* WHEN `examples/phases` is rendered without `-phase` THEN every box is drawn.
- **FR-010** THE SYSTEM SHALL ship `examples/phases`, rendered at every phase in
  `make examples`, and document `phases`, `since`, `until`, view `phase` and `layout`,
  and `-phase` in the skill reference, the JSON schemas and the CLI help.
  *Scenario:* WHEN `make examples` runs THEN it renders the example without a phase and at
  S0, S1, S2, and the diff view at S1 and S2, each render failing the target on its own.

## Properties

- For every valid phased model and every phase P, the model projected at P passes
  `model.Check`, and every edge drawn at P has both ends drawn at P.
- For every phase P after the first, an item is added at P exactly when it lives at P
  and not at the phase before, and removed exactly when the reverse holds.

## Out of scope

Animation (an SVG or HTML that pages through the phases): the own SVG renderer of phase 2
and the tours of phase 4. Model diff between commits: phase 5. Sequence, landscape,
catalog and matrix views at a phase: asked when a diagram needs it. Integration-flow
attributes (data carried, pattern): a later spec, once this one is used.

## Clarifications

Brian asked for the feature on 2026-12-16 ("si ça a sa place dans Noodle, go implem");
the calls below are proposed in ADR-0031 and listed in the PR for his review.

| # | Question | Answer | ADR |
|---|---|---|---|
| 1 | Is `until` inclusive or exclusive? | Exclusive: `until: S2` means gone in S2, so a replacement reads `until: S2` on the old and `since: S2` on the new. | ADR-0031 |
| 2 | May an item carry both phase bounds and `status`? | No: a phased item's status is computed per phase; mixing both would draw two truths. | ADR-0031 |
| 3 | What does a phased model draw without a phase? | Everything, as today (FR-009): the canvas to design the shared layout. | ADR-0031 |
| 4 | Flag or view field? | Both: the view states its default, `-phase` overrides it for a render loop. | ADR-0031 |
| 5 | How do several views share the map? | `layout: <view id>` on the view (FR-006), which also removes the three copies in `examples/topology-diff`, left as they are here. | ADR-0031 |

## Success criteria

Features `PH-*` in `docs/features.json` pass their verify step, graded in `contract.md`.
