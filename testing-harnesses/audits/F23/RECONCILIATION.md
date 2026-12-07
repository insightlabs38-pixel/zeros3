# F23 reconciliation

## Pins and build identity
- Source pin: DF48 close `3ab035dd3ea4498716bac3b1bdce51359120dfa5` (latest closed DF batch at claim,
  08:5x Z on 2026-12-07); `zeros3.go` sha256 `2c18b77d45148dcc95ff3a7a5575c85df0c8bb224b739b3a9a48f72df64cc87d`.
- research/next at claim 41bd40c9, at the confirmation milestone `5212a605` (DF49 still active, not closed).
  main `2ac9caba` unchanged. Parent audit: F22 close `ed606ae96b738886c11876fad71e91198fee261b`.
- Toolchain: host Go 1.24.7; `go.mod` says `go 1.27.0`, so every build auto-downloaded Go 1.27.0
  (first at 08:59 Z). Default flags (no -trimpath), CGO_ENABLED=1, GOAMD64=v1, linux/amd64.
- Incumbent `zeros3` (pristine 3ab035dd): sha256 `0cda61a3617bc55ebc99023bbb3b8031dc033ddf84fe250e783986819486b3b0`.
- Candidate `zeros3-f23p3a1` (P1+P2+P3, offload lookahead 1): sha256
  `153b87fac81602797a4dfc58999413526f164a341fcd3bd2b6340490565be9ec`, source sha256 `05539830…2476285`.
- `zeros3-f23p3` (P1+P2+P3, lookahead 0): sha256 `af20ff0b…ed461`, source `02cf0058…26c1c4`.

## Changes after the pin that touch this question
DF49 (active, 5212a605) adds an incremental live graph and a small multi-entry `packHandles` cache. It does
not change section 13g (remote bodies), `packFile` scan reads, `checkChunksParallel`, `checkPackRecords`,
offload, recall or replication. Patches are checked against both 3ab035dd and 5212a605 (patches/MANIFEST.md).

## Audit and DF dispositions (rechecked on 3ab035dd)
| item | historical claim | disposition here |
|---|---|---|
| F8-001, F14-001 (collect fail-open, CRITICAL) | fixed in DF28/DF38 | ALREADY_FIXED (not reopened); collect refused on a legacy hold (raw/screen-dev/screen-r20.log) and, after recall, deleted only the 5 bodies no stub names (screen-r80.log) |
| F8-002 = F18-006 = F19-011 (backup of offloaded store) | closed by DF38 | ALREADY_FIXED for managed backups; restore -mode local exact on dev and holdout. Unmanaged copies stay unprotected by design; not reopened |
| F8-003 (crash staging) | LOW | not retested; F23-P3 crash tests bound offload orphans to <= lookahead+1 objects and a rerun converges |
| F8-004/F8-005 (dead remote bytes, re-offload) | DF31 | not in scope; online compaction exists (DF31) |
| F7-001/F7-003 (cache integrity) | page cache | rechecked only through DF23 tests; F23-P1 windows are not cached and do not change cache trust |
| F13-005/F13-006 (prefix fetch, page pricing) | 2.4x bytes for 4 KiB | still visible: cold 4 KiB read = 1 GET of 16-48 KiB authenticated pages; no new pricing work (cache sweeps out of scope) |
| DF22 "validated, coalescing, prefetching ranged GET path" | true for cached reads | holds for serve reads; NOT used by uncached whole-pack scans (recall, restore -mode local, tier move, scrub, verify header pass), which issue one serial 32 KiB GET per read call (F23-001) |
| DF22 "offload costs 2.0x pack bytes" | upload + readback | reproduced: 45.1 MB up + 45.6 MB down per 45.1 MB offloaded (F23-006) |
| DF23 read-ahead / disk cache | cached path | confirmed working: warm restart serves sparse reads with 0 remote requests |
| DF29 nested prefetch | decode side | not a network bottleneck on these lanes |
| DF31/DF37 online placement | online offload <=1 GiB/pass | P3 pipelining is offline-only by construction (online publication stays serial under the lease) |
| DF36 "cold/remote reads near floor" | sparse 4 KiB | agreed for one-shot sparse reads (p50 ~1 RTT + server), not for scans or deep verify |
| DF38 managed registry, single owner, stopped-store backup | | preserved; backup create re-reads every remote payload each run (45 MB/run here, F23-009) |
| DF41 3/52 cold-pricing flips | model | not re-run; F23 found no representation decision that the network cost changes on these lanes (IDEAS F23-I010) |
| DF43 materialized protected merge | | not changed; collect cost here is 9 requests and tiny bytes |
| DF46/47/48 carry, live cover, mark memo | local | no network effect measured |

## Cost map (dev set, 95.7 MB logical, 45.1 MB LZRC in 5 remote packs; 80 ms RTT, 100/100 Mbit shared)
| path | requests | remote bytes | wall | floor (bytes/link + RTTs) |
|---|---|---|---|---|
| recall / restore -mode local | 1,379 serial GETs | 45.1 MB | 121 s | ~3.7 s |
| verify -deep | 1,132 GETs, 4 in flight | 84.9 MB (1.88x) | 32 s | ~3.7 s per pass |
| offload | 23 (6 PUT, 5 HEAD, 10 GET, 2 POST) | 45.1 up + 45.6 down | 11.3 s | ~4.5 s duplex |
| tier move cold->warm | 47 | 45.1 MB | 10.4 s | ~3.7 s |
| scrub | 48 | 45.2 MB | 6.0 s | ~3.7 s |
| backup create | 9 | 45.1 MB | 4.4 s | ~3.7 s |
| replication protocol3 (initial) | batches | 1.16x link floor | near floor | |
| sparse 4 KiB cold read | 1 | 16-48 KiB | ~1 RTT | 1 RTT |

## Ranked hypotheses at the screen (ordered by measured gap x lifecycle frequency)
1. Uncached scans pay one RTT per 32 KiB read (recall, restore, tier move, scrub, verify headers): fix with bounded
   sequential windows. Expected 10-18x at 80 ms. Tested: P1. CONFIRMED on dev; holdout below.
2. verify -deep refetches every remote byte about twice and has no read-ahead in the chunk walk: stream the
   header pass (P1) and plan ahead of the chunk walk (P2). Tested. CONFIRMED on dev.
3. Offload is serial per group (upload, then full readback): overlap the next group's upload with this group's
   verification. Tested: P3, opt-in. PROBABLE (one config).
4. Foreground HOL: bulk readers share the fan-out and the link with sparse reads. Priority lanes. NOT
   implemented (IDEAS F23-I004).
5. Replication: a dropped stream window aborts a batch. Selective retry. NOT implemented (F23-I006).
6. backup create reads every remote payload again each run. Incremental backup by content address. NOT
   implemented (F23-I007), DF38 authority rules apply.
