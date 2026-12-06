# Follow-ups

- Preserve sized scratch without increasing system calls on
  larger journal prefixes. Lower cap evidence should be checked
  against real multi-block files, not just an in-memory ReaderAt.
- Whole-open startup now spends less heap here, but other
  journal and object metadata spans still dominate larger roots.
- Nothing here changes verification trust or shares success
  across unrelated open snapshots.
