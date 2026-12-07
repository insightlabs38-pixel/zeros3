# Audit checkpoint
- Status: active; owner bbb4cf9ed8a0f4d4be4418a7; heartbeat 2026-12-07T12:13:51Z; lease until 2026-12-07T12:58:51Z.
- Publication: audit/dot only, within this audit directory. Protected branches untouched.
- Native pin: closed DF49 a43758fb9a605e0da132f2e5d9fc9589ea12a7dc plus selected overlay d5b45e65c5db044a7a024a3bda898152311483945aa7674e0f1a837054070871. [Reproduce](RECENT_DF49.md).
- Latest: [LR244](LR244/README.md) base retention/cold cost, [MA461](MA461/HOLDOUT.md) independent seek proof, [MA464](MA464/README.md) backward scan not selected.
- Next: exact native bounded model sizing, state/source ablations, Parquet probes and prior-release dictionary research.
- Coordination: no write or overlap with active protected purge work. [DF49 journal](indexes/DF49_JOURNAL.tsv), [DF48 history](indexes/DF48_JOURNAL.tsv).
