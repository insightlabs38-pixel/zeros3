# MA3462: qualify portable owner-redo improvements together
Combine paired, checked contiguous preflight (MA3433), bounded large
old-tail quarantine streaming (MA3443) and exact large redo buffer
reservation (MA3457) on the same pinned owner. The sparse extent
path stays a separate optional alternative, not part of this gate.
Require the independent I/O ordering and small/large signed oracles,
a real diagnostic-publication cut and all 11 actual import process
terminations in both native lanes before sealing the combined patch.
Do not add isolated timing/space savings or weaken prior tests.
