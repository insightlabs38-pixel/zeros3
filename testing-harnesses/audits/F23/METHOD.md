# F23 method

## Question and stages
Can ZeroS3 cut end-to-end remote data movement, dependency round trips and foreground tail latency while
keeping authenticated reads, durability, DF38 managed protection and bounded resources? Stages completed:
source reading and call-path tracing (section 13g, verify, replication) -> a real signed-HTTP facility ->
dev screen of every remote lifecycle path under shaped links -> working prototypes (P1, P2, P3) with
exact-oracle and fault tests -> matched dev comparisons -> frozen holdout (HOLDOUT.md, committed at
395250ea before the set existed) -> independent confirmation on the holdout with rotated A/A repetitions
and a fault regime -> patch checks. Not done: real cloud endpoints, TLS, multi-host links, provider pricing.

## Facility (code/)
- Remote endpoint: a disposable `zeros3 serve` (the incumbent binary) on loopback, bucket `f23remote`,
  scratch keys generated per scratch directory (`$W/.f23keys`, mode 600, never published).
- `code/netproxy`: an HTTP/1.1 reverse proxy between the store under test and the endpoint. Shaping:
  one shared token bucket per direction (all connections share the link). A request body is read whole
  and passes the uplink bucket, then the request waits one RTT plus uniform [0, jitter) ms (propagation and
  first byte; keep-alive, no handshake or slow start modeled), then the response body passes the downlink
  bucket. Fault rules matched by method and
  request number (`status:N`, `truncate:B`, `ignore-range`, `bad-range`, `delay`, `drop`). It writes one
  JSON line per request: label, connection id, method, path, Range, status, request and response bytes,
  in-flight count at start, and the split of time into upload, RTT, server and download. It never records
  headers, so no Authorization or signature reaches a receipt.
- `code/loadgen`: an independent SigV4 client (its own signer, not the engine's) with keep-alive. It reads
  whole objects, ranges, sparse 4 KiB and clustered ranges, and checks every byte against the manifest
  file (SHA-256 for whole objects, byte comparison for ranges). Receipts carry TTFB and total ms.
- The store under test runs as CLI commands (`meas.py` records wall, CPU and max RSS; command lines are
  stored with paths removed and secrets redacted) or as `zeros3 serve` for foreground lanes (RSS from VmHWM).
- `ptrace.py` summarizes a label's requests; `dupranges.py` splits fetched bytes into unique and refetched;
  `rounds.py` computes dependency rounds per operation; `lgsum.py` gives p50/p95/p99 per op class.
- HTTP: plain HTTP over loopback, keep-alive; TLS is NOT exercised. The engine's remote client is the
  production code path (signed ranged GET, multipart PUT, HEAD, SigV4) pointed at the proxy.

## Regimes
r20 (20 ms, 1000/1000 Mbit), r80 (80 ms, 100/100 Mbit), rj (40 ms plus uniform 0-10 ms jitter per request, 200/200 Mbit), rf (r80 with
every 9th GET answered 429, one truncated GET and one 500). The link calibration (code/calib.sh,
raw/calib/CALIBRATION.tsv) measures the achieved RTT, single-stream and 4-stream throughput, upload and
duplex against simple transfers, so floors below are computed from calibrated, not nominal, rates.

## Data
- dev: 15 objects, 95.7 MB (Go 1.24.7 tool binaries and source tars, 4 x 6 MiB random), 45.1 MB of LZRC
  records in 5 remote packs. dev2 replaces bin/link and the ssa tar with Go 1.27.0 versions and adds
  bin/vet127 (replication incremental lanes, dependency lane).
- holdout (frozen families, never used in development): host shared libraries (libavcodec, libx265,
  libicudata, libasan), two USTAR tars of /usr/share/perl/5.38.2, and 2 x 6 MiB seeded random.
  Manifest with SHA-256: raw/holdout/manifest.jsonl.
- Placement: `tier policy` cold + `tier rebalance -offload=false` (production LZRC cold records), then
  `remote offload -bundle-below 1 MiB` through the proxy, then DF38 `remote manage -init` and
  `-release-hold -confirm-no-unmanaged-copies`. Store and endpoint are snapshotted together and every
  lane starts from the same snapshot pair.

## Exactness and checks
After every lane that changes the store (offload, recall, tier move, restore), an independent check reads
every object back through the incumbent `serve` with loadgen (unshaped) and runs the incumbent's
`verify -deep`; any mismatch, read error or corrupt/missing/invalid count fails the gate. Foreground lanes
are exact per operation. Scrub and backup have no read-back of their own (backup is checked by restore).
Engine tests for the patches compare bytes and SHA-256 and inject faults at the HTTP layer (httptest).

## Measurement rules
- One lane at a time on a 4 vCPU, 16 GiB host (kernel 6.18). Disclosure: the dev offload A/B
  (raw/screen-dev/lanes o20-*, o80-*) ran while the race test was running (09:40-09:49Z); offload is
  network-bound (0.5 CPU-s), but those numbers are screen-only. The holdout confirmation started after the
  race test ended and ran alone.
- Remote bytes = proxy request + response bytes; requests by verb; unique bytes by range union.
- Floors are labelled models: calibrated link time for the unique bytes plus one RTT per unavoidable
  dependency round. A hindsight floor is not a deployable result.
- Variance: r80 has 3 rotated repetitions plus INC2 (A/A); r20, rj and rf have one repetition (a screen).
- Acceptance rules were frozen in HOLDOUT.md before the holdout data existed; code/conf_eval.py applies
  them literally.

## Not covered (see README and DECISIONS)
S3 versionId: the engine has native history and no versionId API (zeros3.go section 7c), so versionId
signed ranges are not applicable; signed ranged reads of current objects are covered. Real providers, TLS,
power loss and provider-side copy were not tested.
