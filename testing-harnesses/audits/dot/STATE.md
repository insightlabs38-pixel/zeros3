# Audit checkpoint
- Status: active; owner bbb4cf9ed8a0f4d4be4418a7; heartbeat 2026-12-07T10:45:44Z; lease until 2026-12-07T11:30:44Z.
- Publication: audit/dot only, under this audit directory. Protective separation stays unchanged.
- Native pin: closed DF49 a43758fb9a605e0da132f2e5d9fc9589ea12a7dc; raw SHA 125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f; exact isolated audit overlay a3412374df18b4fb4f17682af6703546f53808e20981d2ed822459df71530302. [Reproduce](RECENT_DF49.md).
- Latest: [MA450 v2](MA450/V2.md) lowers native rebuild allocation without the above-cap regression. [MA452](MA452/README.md) hit-only growth alternative not selected.
- Next: qualify MA450 v2 and inner replay, run verified-output clipping as an ablation, and compare fine-layout costs to the optimizer model.
- Coordination: protected DF50 active (precise purge), do not duplicate; Duet remains independent. [DF49 journal](indexes/DF49_JOURNAL.tsv) and [DF48 history](indexes/DF48_JOURNAL.tsv).
