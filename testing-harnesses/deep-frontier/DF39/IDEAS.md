# DF39 ideas and successor handoff (not done; none authorized here)

Candidates for DF40–DF44. DF39 does not launch or authorize any of them.

- **I1 Optimizer index memory (Phase C R5).** Keeping the planning index cache alive for encoding raised peak RSS
  by up to 1.15x on the holdout. Options: drop the cache entries no remaining encode needs, or recycle evicted
  tables (`memclr` is 5% of the profile). Index build is still about half of the optimizer CPU. A cache budget of
  192 MiB measured 0.84x optimize time at +25% RSS on dev; it was not adopted.
- **I2 Index table density.** A full-rate index costs 16 bytes per base byte, so 48 MiB holds about two 3 MB
  bases and the cache thrashes (300 gets, 186 builds on dev seed 1). A denser table, or sampling for large bases,
  changes which matches are found. It needs an outcome-quality frozen rule, not the byte-identity rule DF39 used.
- **I3 `storeRepSource` virtual fallback.** Representation reads resolve components only through physical CAS.
  Production representations do not name another object's CDC chunks, so this is not a correctness gap today.
  A virtual fallback would also make such fixtures (the `cdcref` class) runnable on retired content.
- **I4 cdcbaseline tests on authority stores.** 22 optimizer and admission tests assume a CDC-authoritative
  start. Variants that start from hook-published bodies would test optimizer transitions out of uneconomic
  deltas (`keep-delta -> cdc`), now only covered by the DF39 oracle sequence.
- **I5 Remote count assertions.** The DF38 collect tests assert exact remote object counts, which depend on the
  physical layout. Counting protected or live keys instead would let them run under retirement.
- **I6 DF38 leftovers, not cut here.** Subprocess SIGKILL and ENOSPC lanes for backup create/release, the
  sort-key merge of large protected sets (E5), and local restore dropping `remotemanaged`.
- **I7 Dot backlog.** 302 findings are held by owner direction until the Dot audit completes (see
  `AUDIT_DISPOSITIONS.tsv`). MA17-001 (HIGH) and the MA29/MA30/LR27/LR28/MA38/MA39 MEDIUMs are the first to
  re-examine once Dot closes.
- **I8 F19 handoffs** in `audit/df-f7-f14` belong to their named successors. DF39 kept the F8-001 and F14-001
  gates green.
