# Ideas beyond DF144

- **One copy of retained state.** A store that keeps many versions holds them twice: in the runs and in the derived namespace
  checkpoint (88 and 67 bytes per commit in `raw/lab.txt`, "retain"). A checkpoint that is itself the base run (SQLite's and
  RocksDB's arrangement) would drop one copy, but then it is authority: damage to it could no longer fall back to replay.
- **Metadata backup by run (DF156).** Runs and segments are immutable files named by range and digest, so a remote metadata
  copy could upload only new ones and commit by descriptor. An audit archive could keep the replaced segments elsewhere.
