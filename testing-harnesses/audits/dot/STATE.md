# Audit checkpoint
- Status: active; owner bbb4cf9ed8a0f4d4be4418a7; heartbeat 2026-12-07T09:47:19Z; lease until 2026-12-07T10:32:19Z.
- Publication: audit/dot, in this audit directory only. Last selected publication: 84e2b4eee58c68968e24ebe064a6f42542b1b9dd.
- Native baseline: closed DF48 3ab035dd3ea4498716bac3b1bdce51359120dfa5. Exact selected overlay through MA441: 65e48cbf38e101138fc35f958fc4fd71db60cf4abfb2cc18a87a84a4890289cb. See [reproduction](RECENT_DF48.md).
- Completed here: [MA439](MA439/README.md) and [MA442](MA442/README.md) bitpatch studies, with exact controls and measured caveats; [LR219](LR219/README.md) cost-aware cache study with a paired-read counterexample. Selected and qualified [MA440](MA440/README.md) and [MA441](MA441/README.md) without a wire change.
- Next: evaluate MA443 one-time bitpatch decisions, MA444 compact translation frame cache state and physical-pack pricing for compact directories.
- Coordination: DF49 remains active at dbd29fa4925d850dda39c0e5c59b132b87b0b29b, static checks passed, authority replay pending. No port before explicit closure. The Duet work stays independent.
- Full sequence and artifact links: [DF48 journal](indexes/DF48_JOURNAL.tsv). Prior-state history stays in the branch, not in this checkpoint.
- [LR220](LR220/README.md) verified physical replay economics in fsynced native packs; confirm against paired archives before selecting any recipe format.
- [LR221](LR221/README.md) measured attached-basis pairs on actual native packs. Matched compression settings bring the win; hold the preview until naturally related releases confirm it.
