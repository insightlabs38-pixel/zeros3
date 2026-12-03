# F7 — Content integrity, cache trust and representation authority

**Verdict: COMPLETE** (closed with one MEDIUM finding and two LOW dispositions; no CRITICAL or HIGH).
Audited source `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close; engine = DF26 tested `a477f50`).
Full suite NOT RUN; race detector NOT RUN. Owner-facing detail: `FINDINGS.tsv`, `METHOD.md`, `REPRODUCE.md`.

**Principal question.** Can a new cache, index, residual decoder or representation proof make ZeroS3 accept incorrect
bytes, authorize an invalid dependency, or publish a representation not reconstructible from current durable data?
Within the scope below, no: every proof re-reads durable data through a context without the chunk cache and checks the
whole SHA-256; remote spans, dictionaries, disk pages and recalled packs are hash-checked against locally bound
metadata; residual frames are bounds-checked and matched an independent decoder. The one defect found is in the
feature fence that protects older builds.

| ID | Status | Sev | What |
|----|--------|-----|------|
| F7-002 | CONFIRMED (reproduced) | MEDIUM | A transient read error on a delta's first piece makes `authRecordFeatures` skip the `xd3`/`xd2`/`zw2`/`zn7` fence: a version-3 record became durable while FORMAT.json lacked `xd3`, and a fault-free retry did not fix it. No wrong bytes (old decoders reject v3), but a downgraded build opens the store and fails reads instead of refusing it. Candidate patch fails closed. → DF27 |
| F7-003 | CONFIRMED | LOW | With the chunk cache on, the optimizer re-encoded an object whose CDC chunk had rotted from cached verified bytes; reclaim deleted the rotten chunk unread and verify reports 0 issues, so the media fault leaves no trace. → DF29 |
| F7-001 | DISPROVEN | LOW | DF24's "stale verified content" note: no wrong bytes or invalid dependency at the pin (10/10 exact after apply, reopen, reclaim; fresh proofs pass). DF24's own same-process test asserts a non-invariant and still fails. → DF26 follow-up (test) |

**Evidence summary.**
- DF24 rot, same process, cache on/off: `raw/rot_sameprocess.jsonl` (real engine).
- Fence fail-open before/after patch: `raw/feature_floor_{base,patched}.jsonl`; focused regressions with the patch
  31 PASS / 1 SKIP / 0 FAIL: `raw/regress_F7-002.txt`; `patches/MANIFEST.md`.
- Residual copies: 4,800 ranged reads = whole decode = independent reference; 120 s fuzz clean (shallow):
  `raw/resid_fuzz.txt`.
- Real binary over SigV4: 2,133 signed Range GETs across 12 objects (6 stored as residual deltas, 2 as v1 deltas,
  4 pinned), exact with the chunk cache on and off; verify OK: `raw/http_ranges.txt`.
- Existing DF21/DF23 locator, LZRC, read-index, remote-span and disk-cache damage tests re-run at the pin: 15/15 PASS;
  bounded DF23 fuzz (read index 399,406 execs; LZRC 952 execs, shallow), no failures: `raw/df21_df23_receipts.txt`.

**Limits.** Old-build behaviour after F7-002 is from source (DF24-era `xdParseHeader` rejects v3), not run against
an old binary. packlzrc/remotepack fences, plan cache, decoded-window cache, alternate copies, retired or missing
bases were checked by source trace and existing tests, not new fault injection. Online publication racing GC was not
examined (mutating `authority` commands hold the exclusive store lock). Remote deletion ordering belongs to F8.
Newer research/next commits (DF27 active, provisional) were not re-audited.
