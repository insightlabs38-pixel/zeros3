# F14 development queue

Ordered by risk to acknowledged data, then by cost saved per unit of work. Resource classes:
**S** focused change and tests in one sitting; **M** one DF batch with lanes and qualification;
**L** research spanning batches. No time estimates. "Provisional" means seen on an unqualified DF28 head.

## Now (any batch, before more remote use)

| # | Item | Findings | Target | Class | Verification | Falsifier |
|---|---|---|---|---|---|---|
| N1 | Remote collect uses the store reachability gate (landed at `8915546`, DF28 active: keep it through DF28 close) | F14-001 | `remoteCollect` (patch in `patches/`) | S | `TestF14RemoteCollectLostStub` fails before, passes after; `code/x3_collect_lost_stub.sh one|all` keeps 6/6 bodies on the real binary; DF22/DF23/DF26 remote tests and focused `-race` pass | Any case where collect deletes a body that a live record references |
| N2 | Until N1 lands: do not run `remote collect -apply` on a store whose `verify` is not OK | F14-001 | docs/OPERATIONS.md note | S | doc review | - |
| N3 | Formatting and race gates green | F11-002, F11-009, F11-004 | P3 + `gofmt zeros3.go` (DF28 regression), P6, P4 | S | `code/gates_recheck.sh` prints no gofmt files, rc=0 for both tag lanes, FB08 passes under `-race` | A gate still red at the next DF close |

## DF28 (in progress, Claude's batch; no change asked, only checks for its close)

Integrated provisionally: F10-001/002/004/006 (own implementation), F12-001/002/004 (verbatim), resemblance-index rebuild (F10-007 direction).
Close checks: F10's upgrade test passes (it does at `57b83ea`); adapt F10's floor test to the new gate (its precondition no longer occurs); measure PUT admission latency near the floor with a large plan cache (F14-002, e.g. the F10 ladder's 17,522 entries); whole-store footprint assertion (F11-005); identical plans with the price memo; DF20 retain/churn lanes for cache footprint vs authoritative store (F10-006).

## DF29: remote safety and qualification hygiene (cohesive, M)

1. **Remote liveness from authority** (RC-A): N1 if not yet in; report sidecars without packs and let the operator recall or forget (F8-006); refuse `remote init` with stubs present and no readable REMOTE.json, record bucket/prefix in sidecars (F8-007); `remote status` reports stored, live and dead-member bytes (F8-004 reporting half).
   Gate: F8 harness E1/E6/E7/E8 and F14 X3 on the real binary, all fail closed.
2. **Store-copy safety** (F8-002, D4): per-copy identity so a restored copy refuses `remote collect` until re-adopted; a remote retention floor (or delete-to-trash prefix with expiry). **Owner decision:** whether the floor is on by default and its length.
   Gate: F8 E2 keeps k000/k001 readable after restore when the floor exceeds the copy's age; the copy refuses collect.
3. **Qualification through committed tooling** (F11-001/003/006): P1 + P2 (fast lane 558.6 s → about 60 s measured by F11), P5 seeds and `-fuzzminimizetime 1x`, t1run with a committed allow list, per-test evidence JSON committed, status-set diff against the previous batch.
   Gate: a deliberately skipped test shows up in the diff.
4. **Media-fault trace** (F7-003): hash loose chunks as reclaim deletes them (or scrub before optimize); fix the DF24_ROT_SAMEPROCESS assertion (F7-001).
5. **Small consolidations**: DEFLATE level-6 helpers through `xdDeflate` (F12-007); canonical .tgz recipe in the plan cache (F9-006: 23 s CPU and 92 MB writes per pass today).

## DF30: optimizer proportionality, then cold delta coding (L)

1. Scope-proportional slices (F12 plan): per-family summary of out-of-scope references kept by commits, candidates only for unsettled partitions (F10-007), deterministic objective (F12-003), fixed per-transition write price (F10-005). Gate: one-family slice < 0.5 s and < 10 MB read at 4,096 contents (F12 overlay), unchanged pass sublinear in contents, identical plans. Then rerun DF27's CPU rule; D7 default stays deferred until it passes.
2. Per-frame LZRC for XD programs behind an `xd` fence, residuals kept (F9-003/009). Falsifier: < 5% on grep/sed/BusyBox families or cold replay misses its latency tier. Then windowed residuals (F9-005) once an authentic > 32 MiB family is available.

## DF31: remote read path, remote maintenance, structure (L)

1. Prefix fetch: read index v2 with 16 KiB checkpoints and compressed-page SHA-256 (F13-005); design partial-block authentication first. Then 128 KiB cold blocks (F9-008) and per-remote-class page size (F13-006). Falsifier: page bytes for 4 KiB cold reads not below today's, or any unauthenticated byte served.
2. Remote compaction and re-offload under the DF27 scheduler (F8-004, F8-005).
3. Structure: Store-owned config and remote client, one cache budget registry (F12-008, F10-003), generated source map (F12-005), dead-code removal after a format check (F12-006).

## Before any release positioning or durability claim

- Equal-contract competitor re-baseline on a release candidate (F13-001..004); restate C19 now in docs (F13-001).
- Real provider, slow-link and clock-skew runs; real power-loss and media evidence (D16, owner: may spend money).
- Report codec gains against matched zlib-6 absolute bytes (F9-001).

## Testing cost savings already measured

- Fast lane: 558.6 s → 60.3 s with refreshed costs (F11-001, P1/P2).
- Short fuzz windows: 43 → 247,861 execs in 30 s with `-fuzzminimizetime 1x` (F11-006).
- Do not tier or shard the crash matrix until a mutation matrix shows what it catches (F11).
