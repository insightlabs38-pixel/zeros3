# MA3138 · Do not charge a rejected second-pass base group

The current second pass increments its compact-trial counter before
checking whether a base group fits, then discards an over-budget group
without removing its charge. A later cheaper group can miss despite
actual room. Prototype compare-and-reserve at the same full-group
granularity. Do not change first-pass descriptors, layout, encoder
or shortlist. Both arms start from the same program cap.

First confirm the deterministic uneven-group boundary. Then compare
complete option graphs with real long-ranked histories and constrained
caps, tracking accepted compact bytes, zero-locality retention and
fallback work. The native assessment uses two planner workers; a
subsequent one-worker control can isolate scheduling effects. If
extra zero-locality retention offsets a gain, keep it experimental.
