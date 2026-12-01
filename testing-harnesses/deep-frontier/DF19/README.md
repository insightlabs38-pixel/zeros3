# DF19 · Read throughput, range access and concurrent serving

## Decision

On maintained stores the read path was mostly DEFLATE decoding, not I/O,
locks or scheduling. A table-driven in-memory inflater (`inflateExact`) for
pack records, restartable blocks and XD delta frames is now the default.
It passed every frozen held-out rule: on a DEFLATE-packed store throughput
was **1.59×** (median of 14 points, range 1.01–1.73), CPU per request 0.64×
and p99 0.58×. On a delta store the figures were **1.15×** (0.99–1.22),
0.87× and 0.87×. Formats, acceptance rules and SHA-256 verification are
unchanged. The bulk-read yield and larger chunk caches are explicit
operating points, not defaults. [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Reproduce](REPRODUCE.md)

## What limited throughput

The harness drives signed GETs from 1 to 256 clients over 8,605 authentic
development keys (309 MB): 4 KiB / 64 KiB / 1 MiB ranges, sequential and
whole objects, tar members, Zipf and hot popularity, a concurrent
PUT/DELETE writer, online GC + repack, and cold pages. In baseline profiles
of the mixed workload (8 clients, 2 cores), raw ingest packs spend 39% of
process CPU in SHA-256 and 39% in syscalls. After `repack -compression auto`,
`compress/flate` takes 55%, SHA-256 18% and syscalls 17%. Mutex delay was
0.41 ms in total over the 8 s profile, and blocking time was HTTP client
waits. [Profiles](raw/profiles)

## Exact inflate

The new decoder uses a 64-bit bit buffer kept in registers, 10/8-bit primary
tables with second-level tables, up to three literals per refill and 8-byte
match copies. Bounded outputs grow in place. It returns the same
accept/reject decision and bytes as the replaced `compress/flate` path on
every differential, corruption and truncation case, and across 1,026,842
fuzz executions of the final form. On the 15,721 real records of the dev
store, decode plus SHA-256 rose from 225 to 383–398 MB/s on one core.
[Records](raw/inflate-records.txt)

| Evidence (2 cores unless noted) | Throughput | CPU/request | p99 |
| --- | ---: | ---: | ---: |
| Screen, raw CDC control, 29 points | 0.99× | 1.01× | 1.00× |
| Screen, DEFLATE packs (cdc-z), 29 points | 1.27× | 0.79× | 0.74× |
| Screen, 32 KiB restartable blocks, 29 points | 1.25× | 0.81× | 0.76× |
| Screen, delta store, 29 points (yield on) | 1.32× | 0.77× | 0.75× |
| 4 cores, cdc-z / delta, 6 mixed points | 1.36× / 1.27× | 0.74× / 0.80× | 0.71× / 0.78× |
| **Held-out frozen, cdc-z, 14 points × 2 reps** | **1.59×** | **0.64×** | **0.58×** |
| **Held-out frozen, delta, 14 points × 2 reps** | **1.15×** | **0.87×** | **0.87×** |

Values are medians of candidate/baseline ratios at matched points.
Peak heap and RSS were unchanged (median 1.00×, max 1.09×). Allocation per
request fell 6–8%, context switches 25–38% and GC cycles 12%. A hot single
key stays neutral (0.99–1.01×), because cached chunks need no decode. The
held-out families are TypeScript, caniuse, sed, libcurl, mime-db and gzip,
acquired twice in opposite order. Every run returned exact bytes, and
acknowledged writes read back exactly.
[Confirmation](raw/confirm-verdict.md) · [Raw rows](raw)

## Operating points and negative results

- **Bulk-read yield** (`ZEROS3_READ_YIELD_KIB`, off by default): an
  unbounded `Gosched` per 256 KiB starved whole reads at 32–64 clients,
  with whole p99 2.0–2.8×. Bounding it, so a reader stops yielding after one
  wait of more than 1 ms, removed the starvation. On raw CDC packs it then
  lowered small-read p99 to 0.73–0.96×. On cdc-z it was neutral (0.95×).
  On the delta store it was slightly worse (1.10×; up to 1.21× at 64 clients).
- **Chunk cache budget** (`ZEROS3_CHUNK_CACHE_MIB`, 16 clients) is the
  largest remaining lever. Raising 32 MiB to 256 MiB gave cdc-z 4 KiB ranges
  2.5× (hit rate 0.58 → 1.00, using 217 MiB). It gave delta mixed 1.48×
  (hit rate 0.56 → 0.96, using 90 MiB) and cdc-z mixed 1.09×. Disabling the
  cache cost 11–57%. The default stays 32 MiB, and a deployment should
  size the cache to its verified base working set.
- **Two pipeline workers at 2 cores**: one whole-read client on cdc-z ran
  1.48× faster. All other points were neutral with 4–6% more CPU, and delta
  reads do not use the pipeline.
- **Wide and maintained**: at 128/256 clients cdc-z ran 1.57× / 1.44×.
  During PUT/DELETE with online GC + repack passes it ran 1.18–1.44×. Those
  passes reclaimed 0 B because history still retains the overwritten data.

## Remaining limits and scope

After the change, SHA-256 is the largest per-byte cost, at 27% of delta-store
CPU. Socket I/O comes next. Further gains need fewer re-verifications (a
larger cache) or cheaper hashing, not faster decode. Not run in this batch:
S3-style remote range coalescing (the engine has no remote pack backend),
speculative prefetch, the DF16 dictionary lane, and hosts other than this
4-vCPU VM. In this harness the client shares the process, so CPU includes
client signing and comparison in both arms.

The full suite passed 1,798 top-level tests. Its seven failures match DF18's
record, and `TestB9ExeRepresentation` fails identically on the unmodified
baseline. Race, `go vet` and the single-file build passed.
[Qualification](raw/qualification-full-summary.txt) · [Fuzz and race](raw/fuzz-race.txt)
