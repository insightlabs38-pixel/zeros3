# DF28 ledger

## Reconciliation checkpoint (2026-12-03T08:10Z, run 0f391385…)

**Baseline.** research/next `e8e86c5` (DF27 close; engine as qualified at `fcc250c` + test-only `224a317`).
main `2ac9cab` unchanged. Go 1.27.0, linux/amd64, 4 vCPU, 15 GiB RAM, ext4 on virtio. Claim `4712161`.

**Predecessors (read from reports and source).** DF23 LZRC cold codec + read index + disk page cache
(default, fenced `packlzrc`). DF24 plan cache (default, disposable, 256 MiB budget). DF25 residual copies
(default, fenced `xd3`); canonical/deep streams opt-in. DF26 disk-full and upload-memory resilience
(default, no format change). DF27 native optimize scheduler (`serve -maintenance optimize`, opt-in mode);
CPU rule failed (batching saves ~3% over eager), final-store rule failed on held-out. All closed explicitly.

**Audit branch `audit/df-f7-f14` at `81fcd65`** (F7–F10, F12 closed LIMITED; F11 active). No CONFIRMED
integrity/authorization/durability defect is open against the live head. Relevant:
F10-001/002/006 (plan cache keeps dead entries: 9–13× authoritative store after retention; lock-up after
an upgrade; no yield at the free-space floor), F10-004 (budget counts logical, small entries allocate 1.8×),
F10-007 / F12-001 (unchanged and scoped passes are store-proportional; 89–91% of a scoped slice re-reads
and re-DEFLATEs out-of-scope raw chunks), F12-002/004 (remote client lifetime, unbounded cache file handles),
F12-007 (duplicate DEFLATE helpers), F9-003 (per-frame LZRC for XD programs, −5…−18% delta bytes; format).

**Ranked bottlenecks (system frontier: allocation, CPU, writes).**
1. Plan-cache footprint and writes: DF24 dev lane 38 MB cache vs 6.3 MB store; write amp 1.10→1.34;
   most of it dead after retention/upgrade. Disposable, but it is allocation the operator pays.
2. Optimizer CPU proportional to store size, not change (scheduler slices, unchanged passes) — the cause
   of DF27's failed CPU rule and of poor slice scaling.
3. Resource hygiene of the remote cache (fd count) and client lifetime.
4. Cold delta coding (F9-003): storage, needs a format fence; only if 1–3 close early.

**Hypotheses / falsifiers.**
- H1: reclaiming entries unused across complete passes (plus the F10-001 refused-bytes rule) cuts the cache
  footprint by ≥3× on authentic lifecycles with ≤10% more optimize CPU. Falsified if CPU rises >10% or
  footprint falls <2×.
- H2: memoizing verified content prices and skipping derivation for settled work makes scoped slices
  ≥4× cheaper and unchanged passes materially cheaper with identical plans. Falsified if plans differ or
  CPU gains <2×.
- Controls: starting engine `e8e86c5` binary; cache-off control; identical plans checked per epoch.

**Deferred.** F8-004..007 remote lifecycle, F7-003 scrub, F12-005/006/008 restructuring, F9-005/008/010/011
codec format research, F10-005 write pricing: outside this batch's selected bottlenecks unless time allows.

## Milestones (commits on research/next)

| commit | milestone | evidence |
|---|---|---|
| `86b01be` | plan cache: complete-pass reclamation, block accounting, floor yield, gate trim | DF28 tests; lifecycle dev/held-out (M1 binary): identical plans, alloc −30% / −26%, CPU 0.96x / 1.03x |
| `57b83ea` | audit F12-001/002/004 integrated (F12 close test: settle connection baseline, leak = positive count) | F12 tests 12x |
| `9540aae`, `a8fc90b` | resemblance index: counting sort, parallel arrays, adaptive directory | `TestDF28RSIndexExact`; scale ladder |
| `8915546` | audit F14-001 (CRITICAL) remote collect gate | reproduced on live head before the fix (1 / 6 bodies deleted); F14/F8/DF22/DF23 remote tests, race |
| `10dbac1` | block verification (base-major), LRU base-index cache | `TestDF28WarmVerifyExact`; cold plan 62.6 → 50.5 s |
| `d0e50d5` | source map; engine frozen for final lanes | lifecycle, scale, S3 lanes |
| `4a42dac` | audit F14-002: trims keep a quarter-floor headroom, back off 10 s after a trim that frees nothing | `TestDF28SpaceGateTrimsPlanCache` |

## Audit dispositions (audit/df-f7-f14 read at 81fcd65, 29e9878, 899c9b8)

| finding | disposition |
|---|---|
| F14-001 CRITICAL | **Fixed** (`8915546`), reproduced independently first. |
| F14-002 LOW | **Fixed** (`4a42dac`): bounded trim work near the floor. |
| F10-001 MEDIUM | **Fixed** by design (complete-pass reclamation + refused-bytes target); `TestDF28PlanCacheUpgrade`. |
| F10-002 MEDIUM | **Fixed**: the space gate trims the plan cache before refusing (the "full fix" F10 asked for); finish also evicts while short. |
| F10-004 LOW | **Fixed**: budget counts st_blocks (4 KiB rounding for new entries). |
| F10-006 LOW | **Fixed**: `TestDF28PlanCacheRetention`. |
| F10-007 LOW | **Partly fixed**: index constant factors (unchanged pass 0.49x at 3,073 contents); still store-proportional. |
| F12-001 MEDIUM | **Integrated** (patch sha256 d0a765df…, applied verbatim). |
| F12-002 / F12-004 | **Integrated** (c5e9030e…, 5a1dc18e…); close test made robust to unrelated connections. |
| F8-002 HIGH | **Accepted as operator contract, deferred**: an old filesystem copy shares the remote namespace; the original store's collect of its own retired packs is correct. The engine cannot see foreign copies without a remote registry. OPERATIONS.md (DF27) documents bucket versioning or export. |
| F8-004..007, F7-003 | Deferred (remote lifecycle / scrub); no DF28 change touches those paths. |
| F9-003/005/008/010/011 | Deferred: format work on cold coding; DF28 chose system CPU and footprint (measured larger). |
| F10-003, F10-005 | Deferred: remote cache slot alignment; transition write pricing. |
| F12-003/005/006/007/008 | Deferred: determinism, source-map generation, dead code, helper and config consolidation. |
| F9-007/012/013 | Negative results; nothing to do. |

## Close checklist

- Final lanes on `d0e50d5`, qualification on the final engine (see raw/qualification.txt).
- No DF29, no merge, no schedule change.
