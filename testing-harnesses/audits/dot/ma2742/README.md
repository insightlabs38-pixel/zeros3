# MA2742: measure the outside-lock builder under real publication

36 traces over the same 8,192-pack fixture, with one and four
writers each publishing 576 new plus 48 identical packs. Both
synchronous-build placebo labels and the prepared-build arm
matched final pack IDs and all reopened bytes.

With four writers, moving construction out of the lock reduced
paired p95 lock wait to 0.368× (five of six lower), but held-p99
was 1.022× (only three of six lower), and whole wall time 0.991×.
The prepared variant built four hints on the median run instead
of three. Single-writer wall was 1.051× and held-p99 essentially
unchanged. The synchronous placebo itself was 1.137× on four-writer
held-p99; distinguish bench variance from changing the algorithm.

The outside-lock variant misses its predeclared held-p99 gate.
Keep the simpler MA2738 implementation that passed the whole
publication holdout; preserve MA2741 as research rather than
adding a new default. Instrumentation is not a production patch.
