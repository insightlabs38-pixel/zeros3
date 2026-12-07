# Audit checkpoint
- Status: active; owner bbb4cf9ed8a0f4d4be4418a7; heartbeat 2026-12-07T10:36:15Z; lease until 2026-12-07T11:21:15Z.
- Publication: audit/dot only, under this directory. Last selected patch: 05195818a75cb95b19badf7a3064bc46c12235d3.
- Baseline: closed DF48 3ab035dd3ea4498716bac3b1bdce51359120dfa5; exact selected overlay through MA443 9533bb5467cae557dfe4ab7eb0808c2e18f9ddcf2dc865f964789cb4212b8d54. See [reproduction](RECENT_DF48.md).
- Latest: MA445 mixed histories qualified under existing policy; MA448 carried as limited only; [MA450](MA450/README.md) found a verified graph rebuild sizing gain with an above-cap counterexample.
- Next: rerun DF49 port with graph-backed pack census guard, differential graph v2 and native bitwriter experiments, then recheck the mixed basis patch on the qualified source.
- Coordination: DF49 explicitly closed PARTIAL at a43758fb9a605e0da132f2e5d9fc9589ea12a7dc. Raw final engine SHA 125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f. DF48 is the tested pin until the isolated port qualifies. Duet stays independent.
- Full sequence: [DF48 journal](indexes/DF48_JOURNAL.tsv).
- DF50 is active read-only (precise purge); no changes here to protected branches and no overlapping purge work.
