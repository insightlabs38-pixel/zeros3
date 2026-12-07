# Audit checkpoint
- Status: active; owner bbb4cf9ed8a0f4d4be4418a7; heartbeat 2026-12-07T10:36:15Z; lease until 2026-12-07T11:21:15Z.
- Publication: audit/dot only, under this directory. Last selected patch: 05195818a75cb95b19badf7a3064bc46c12235d3.
- Baseline: closed DF48 3ab035dd3ea4498716bac3b1bdce51359120dfa5; exact selected overlay through MA443 9533bb5467cae557dfe4ab7eb0808c2e18f9ddcf2dc865f964789cb4212b8d54. See [reproduction](RECENT_DF48.md).
- Latest: MA450 demonstrated bounded graph sizing with an above-cap counterexample; [MA451](MA451/README.md) found a materially lower-allocation native replay path and separated the cost of its alternatives.
- Next: qualify MA451 inner-only, finish DF49 overlap guard qualification, rerun mixed archive patch on the new pin, and complete graph sizing ablations.
- Coordination: DF49 explicitly closed PARTIAL at a43758fb9a605e0da132f2e5d9fc9589ea12a7dc. Raw final engine SHA 125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f. DF48 is the tested pin until the isolated port qualifies. Duet stays independent.
- Full sequence: [DF48 journal](indexes/DF48_JOURNAL.tsv).
- DF50 is active read-only (precise purge); no changes here to protected branches and no overlapping purge work.
