# F11 — testing architecture, qualification integrity and development efficiency

**Verdict: LIMITED** (concluded for the normal root suite, the DF21-DF27 history and the fast lane; race, authority and
lab lanes only sampled, see "Not covered"). Source `e8e86c5` (research/next, DF27 close; engine = DF27-qualified
`fcc250c`). Go 1.27.0, 4 vCPU host shared with F12. No CRITICAL or HIGH finding; no missed engine regression found:
the root suite passes at head (1871 pass, 233 skip, 0 fail) and three mutants of relaxed assertions are all caught.

## What matters
1. **The "fast" lane takes 9 minutes** (F11-001, MEDIUM). The committed cost file knows 1317 of 2104 tests and
   `-fast` includes unknown ones: `validate.sh fast` runs 1995 tests in 558.6 s. Refreshed costs: 1817 tests, 60.3 s.
   Patches P1 (costs) + P2 (t1run reports unknown costs and refuses a mostly-unknown `-fast` selection).
2. **Mandatory gates are red at the qualified head**, so `qualify.sh` cannot pass as committed (last recorded
   PASS 2026-11-19, bf3e82b): gofmt fails on one test file since 2026-11-26 while two DF receipts say "gofmt clean" (F11-002, P3);
   TestFB08NativeWireSelection fails under -race since it was added (F11-009, P6); 204 of 233 skips are outside
   the allow-skip list.
3. **DF batch qualification is not reproducible from the repository** (F11-003, MEDIUM): an uncommitted partition
   runner, count-only receipts, no skip gate. The counts check out (DF22 2041, DF27 2104) and per-test status has not
   drifted since DF21, but nothing would show a test that quietly turned into a skip. Use t1run with a committed
   allow list and commit its evidence JSON.
4. Smaller: the b8bench lane does not compile (F11-004, P4); the DF24 plan-cache exclusion is load-bearing for two
   size assertions (F11-005); short fuzz windows on FuzzXDeltaEnvelope spend their time minimizing, 43 vs 247,861
   execs per 30 s, and its seeds miss the DF25 residual mode (F11-006, P5); 185 test-seam assignments sit outside
   defer/Cleanup (F11-007); the DF27 drain cap was widened for normal builds (F11-008, P6).

## Historical verdicts
DF21 baseline repairs are legitimate spec changes; DF24's cache exclusion is disclosed and bounded but hides cache
bytes from size checks; DF25 (DF16 envelope) and DF26 (journal ENOSPC) relaxations still catch their regressions
(mutants M1-M3 killed); the DF22 resumed suite is complete by count; the FB08 race failure is real and pre-existing
(fails at the DF21 close d0f476c). Table in REPORT.md.

## Patches (patches/, MANIFEST.md)
Six unified diffs against e8e86c5, each `git apply --check`ed on a pristine worktree and verified together in a clean
one (gofmt, vet incl. b8bench, t1run tests, FB08/DF27/fuzz seeds normal and FB08 under -race, fast lane end to end).
Test and harness only; no engine change. They are candidates for Claude to review, not applied anywhere.

## Recommended order for Claude (at the next DF milestone, no mid-batch refactor)
P3 + P4 (trivial) -> P1 + P2 (fast lane back to ~60 s) -> P6 (race lane green) -> P5 and `-fuzzminimizetime 1x` for
short fuzz windows -> qualify the next batch through t1run with a committed allow list (F11-003). Crash-matrix
sharding or tiering (REPORT.md rows 5-6) only after a mutation matrix; tiering is estimated, not proven.

## Not covered
NOT RUN: full race suite, authority modes, full qualify.sh, the 72 tag-gated tests (vet only), env-gated lab lanes,
race cost refresh, crash-matrix mutation matrix, more than one shuffle seed. Files: FINDINGS.tsv / FINDINGS.md,
REPORT.md (rankings, queue, coverage table), METHOD.md, REPRODUCE.md, STATE.md, raw/, code/, patches/.
