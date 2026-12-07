# Audit checkpoint
- Status: active; owner bbb4cf9ed8a0f4d4be4418a7; heartbeat 2026-12-07T10:55:25Z; lease until 2026-12-07T11:40:25Z.
- Publication: audit/dot only, within this audit directory. Protected branches untouched.
- Native pin: closed DF49 a43758fb9a605e0da132f2e5d9fc9589ea12a7dc; raw SHA 125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f. Selected overlay through MA451: 65be1c2999e2aca494b4ae396ad19ea10fe0f4974e4ec3e404e5b0b166e2f249. [Reproduce](RECENT_DF49.md).
- Latest: [MA451](MA451/QUALIFICATION.md) selects the inner-only replay reduction after three-family and forward checks. MA445 still qualifies as an independent explicit-policy patch. LR237 ruled out naïve graph sharding.
- Next: qualify guarded graph sizing, test streaming verify-and-clip vs MA451, calibrate physical basis layouts against the native model.
- Coordination: protected DF50 purge work is separate; Duet stays independent. [DF49 journal](indexes/DF49_JOURNAL.tsv), [DF48 history](indexes/DF48_JOURNAL.tsv).
