# MA3119 — count persisted histories that are entirely protected

Frozen DF94 engine, generated 420-key namespace with real consolidated
pages, not a release corpus or an applied prune. Six retention cases
and 960 exact plans per focused and race phase. On the held-all lane,
combined allocation fell 672,378→72,042 bytes (89.3%); on mixed
retention 746,108→579,888 (22.3%); on fully eligible 901,768→880,028
(2.4%, attributable to the separate ordered path). The held-all lane's
paired elapsed ratio was 0.221× vs 1.098× for identical stock, but this
does not establish performance on a natural current-owner cohort.

Keep the experiment separate. Static follow-up: the checked root walker
and full legacy time decoder can return differently classified errors on
an unreadable row. The fast path must fall back to the original decoder
on any root-walker error, preserving prior namespace-health behavior.
MA3142 tests the real release history, and MA3154 isolates a clean current
port that does not combine ordering or sparse selection changes.
