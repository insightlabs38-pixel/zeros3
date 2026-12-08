# DF54 handoff · end of DF45-54 (evidence-ranked)

## Architecture and contracts now native (research/next; each batch's DESIGN.md)
| batch | adopted | persistent? | lifecycle / proof |
|---|---|---|---|
| DF45 | semantic plan-cache kinds C D E O P R S, producer-identity keys | disposable `plan-cache/` | hit is never proof; publication re-proves |
| DF46-48 | encoded carry, DF47 live-cover repair, DF48 mark memo (damage bound 1/8 manifests per mark) | no | memo in memory |
| DF49 | incremental live graph for stores without authority bodies; kept proof slices | no | full-scan fallback in the same pass |
| DF50 | precise served-cache purge on prune; embedded-source producer guard | no | 16384-digest tombstone ring, wholesale fallback |
| DF51 | LZRC literal-price memo, lazy reset, cold dictionary screens | no | stream-identical |
| DF52 | pack format 2 (16 B record header), `packhdr2` fence, explicit migration | **yes** | old builds refuse by name; routine maintenance never moves format |
| DF53 | one anchor index per base per pass; retained option programs; predicted trials | no | in-memory, 32 MiB caps; apply re-proves |
| DF54 | scoped slices never evict other families' plan-cache entries (D2); whole-store sweep after removals (D3) | no | dead entries evicted by the next complete pass after a removal |

## Whole-system cost map (this host; raw/phaseA, raw/dev, raw/h54)
- One-shot (DF28 lane, 346 MB): offline optimize 43.7 s wall / 105.6 CPU-s (DF28: 141 / 393). Store 71.8 MB
  authoritative + 37.3 MB plan cache; restic 110.4 MB at 4.0 CPU-s; RustFS 347.9 MB. Whole p99 16 -> 72 ms after
  maintenance (RustFS 25 ms); ranges unchanged (4 KiB p99 2.8 ms vs RustFS 3.3).
- Continuous service (14 epochs, retention 3, DF20 dev): ZeroS3 DF54 114.3 MB total (97.3 auth) vs RustFS 170.3 MB;
  integrated byte-time 1.35 vs 2.07 epoch-GB. Online maintenance 173 CPU-s (DF53: 241) vs none for RustFS;
  maintenance writes 111 MB (DF53: 220); peak RSS 746 MB (DF53: 798) vs 181 MB.
- h54 holdout (5 fresh npm families): maintenance CPU 0.423x of DF53, identical authoritative bytes.

## Residual costs, ranked by measured leverage
1. **Option trials in steady state** (D54-I1/I2): 45% of server CPU; DEFLATE envelope pricing ~26%, MatchLocal ~20%.
   ~100 fresh trials per 5-family release epoch, mostly new (target, base) pairs from newest-whole order.
2. **Peak RSS of online maintenance** (D54-I4): 4x RustFS; unbounded slices raise it to 1.27 GB.
3. **Whole-read tail after maintenance** (D54-I3): depth-2 reverse chains; digest overlap is not the lever (5-8%).
4. Plan cache is 15-50% of the authoritative bytes on these workloads (bounded by 256 MiB; disposable).

## Failed / negative (kept)
D54-D1 digest overlap (code/negative); H54-1 unbounded/warm online slices; DF51 cold-dictionary lifetime; DF53 R7
(GC pacing of consecutive in-process passes, qualified tradeoff).

## Qualification debt and untested
No new format here. Still NOT RUN across DF45-54: real provider/WAN (shaped-link lane not exercised in DF54),
power loss, multi-TB scale, MinIO (unavailable), borg/zstd CLI controls, remote backup churn in the lifecycle lane,
concurrent read/write during maintenance at scale. DF48 delayed damage-detection bound and DF49 authority-body
stores (still DF48 memo) remain owner decisions. Sweep cost on 100k+ object stores unmeasured (D54-I6).

## Next discriminating experiments (successor, when authorized)
1. D54-I1: bound-pruned trial pricing with regret on DF20 dev + h54 (CPU vs stored bytes, exact reads).
2. D54-I4: per-slice memory admission; hwm vs CPU on the lifecycle lane.
3. D54-I6: sweep cost and dead-entry bound on a synthetic 100k-object store with daily prunes.
4. Lifecycle lane with `-maintenance-placement` and a local S3 remote behind a shaped link (remote churn, requests).
