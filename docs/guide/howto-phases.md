# How to draw a roadmap in several stable states

A transformation is explained as a few stable states on the same background: the reader
pages through them and sees boxes appear and disappear in place (ADR-0031). One model and
one layout hold every state.

1. In `model.yaml`, list the states in order, then bound what does not live in all of
   them. `since` is the first state an item lives in; `until` is the state it is gone in:

   ```yaml
   phases: [S0, S1, S2]
   elements:
     - {id: legacy, kind: backend, title: Legacy ERP, until: S2}
     - {id: erp, kind: backend, title: Subscription ERP, since: S2}
   ```

   An element without bounds takes its zone's; a connection without bounds lives while
   both its ends do. A phased model uses no `status` or `target`: noodle computes them.

2. Draw one view and one layout with every box of every state. Rendering without
   `-phase` shows them all, which is where you place them.

3. Render each state:

   ```bash
   for p in S0 S1 S2; do noodle render examples/phases -view map -phase $p -o map-$p.drawio; done
   ```

   Each state is linted as it is drawn, so a box absent from a state never blocks it.

4. To show what each state changes, add a view with `state: diff` and `layout: map`: it
   uses the same layout file. `-phase S2` draws what S2 adds and removes over S1, the rest
   dimmed, with the code of the diff how-to.

A view can also pin its state with `phase: S1`; the `-phase` flag wins over it.
