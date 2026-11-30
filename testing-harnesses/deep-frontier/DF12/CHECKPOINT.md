# DF12 checkpoint

Status: OPEN. Candidates and held-out inputs are frozen.

- DF10 and DF11 are closed. DF11 finished at `cac696f`.
- The preregistration and data pins are at `52aeac5`. Frozen
  implementations and development evidence are at `84fbfa2`.
- The cut oracle and the landmark scan comparison passed. The qualified
  native tree fixture checked byte identity, disjoint and corrupt leaf
  handling, signed PUT, closure export/import and scoped repair.
- The archived first-run log covers M4 tar, BusyBox ELF, MDN JSON
  and M4 gzip. The unchanged mixed policy hit the inherited 75 s
  harness deadline on M4 tar. All other first-run lanes passed.
  The harness allows 3 minutes for subsequent mixed attempts.
- Complete the reverse-order run from the independent acquisition.
  Retry only the timed-out first-run baseline and preserve both
  receipts. The frozen candidate
  choices remain unchanged.
- Run the same-tree range comparison, logical closure inventory, focused
  race suite and single-file build before deciding what to retain.
- Preserve `main` and keep the wake-up enabled until the verified
  DF12 close. The authorized research ends with this batch.

[Design](FROZEN.md) · [Reproduction](REPRODUCE.md) · [Evidence](raw/)
