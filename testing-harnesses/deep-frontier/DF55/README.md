# DF55 · I/O convergence and correctness

**Verdict: DF55_PARTIAL.** DF55 closes a high-severity data-loss defect class in request dispatch. It adds a new verify -deep independence fix and five F24 operability fixes. Remote scans now use bounded windows: on a real signed endpoint at 80 ms / 100 Mbit, recall and local restore are 14–17x faster.
The final engine passed every frozen rule of the fresh confirmation h55b except one. Unshaped (loopback) verify -deep got 1.256x slower, against a limit of 1.15. That is the cost of streaming whole offloaded packs to prove them independently of the cache.
The first frozen candidate also failed verify -deep on h55: large stores evicted the seeded pages. That failure is kept as recorded.
Source: DF54 close `cab7cb4d` (engine `dd7524ab`). Audit evidence F22–F24 (`audit/df-f7-f14` @ `50ec6ae2`) was read only.
Final engine `zeros3.go` `06fcfb4f…` = confirmed `29211977…` + source-map digits. Its binary differs from the confirmed one only in build IDs.
[LEDGER.md](LEDGER.md) holds pins, claims, frozen rules, commands and identities. [IDEAS.md](IDEAS.md) holds next experiments.

## Correctness (each reproduced on DF54 first, through real signed requests)
- **D55-V (F24-001 HIGH and its class).** boto3 1.35.36 against DF54 (raw/dispatch):
  - `DeleteObject(VersionId=<old>)` deleted the current object. After keep-versions-0 passes it was gone for good.
  - `Get`/`HeadObject(VersionId)` served the current bytes.
  - `PutObjectTagging` replaced the object's bytes with the XML document, and `PutObjectAcl` replaced them with 0 bytes.
  - `DeleteObjectTagging` deleted the object, `DeleteBucketCors` deleted an empty bucket, and `PutBucketVersioning` returned OK.

  `refuseUnsupportedQuery` now runs before any read or mutation:
  - 400 InvalidArgument for a malformed query, or for a `versionId` that is empty, repeated or not `null`;
  - 501 NotImplemented for the 11 object and 25 bucket subresources, and for `partNumber` without `uploadId`.

  `versionId=null` still names the current object. Batch delete and copy-source already refused version ids. This is a refusal, not S3 Versioning support.
- **D55-D (new).** verify -deep checked offloaded chunks against the remote page and disk caches. With a warm cache it reported 4 of 6 damaged remote records; the cold control reported 6. Now each offloaded pack holding a referenced chunk is streamed once from the object through `verifyPackFile` (body digest, every header, every decoded digest). A pack that fails has its cached pages dropped, so its chunks are re-read and reported individually. Payload damage is found warm, cold and in the same process.
- **F24 operability.**
  - 004: offline gc and repack exited 0 after a failed seal. They now exit non-zero.
  - 005: when a real server hit 16 descriptors, DF54 answered "manifest … corrupt". DF55 answers 503 SlowDown (177 of 180 requests).
  - 006: a retried release after a lost acknowledgement is recognised, and the registry is unchanged.
  - 008: pack staging files older than 15 minutes are removed at owner open.
  - 003, on a 32 MiB tmpfs with the floor at 0: DF54 completed 69 of 507 deletes, left 0 B free, and gc exited 0. DF55 releases a 2 MiB ballast, completes 475 of 475 deletes, takes PUTs again, and gc frees 33 MB.
  - 007 (a killed offload leaves multipart uploads) is by design and deferred.

## Data movement
- **D55-R** extends F23-P1 for pack format 2 and adds bounds:
  - each uncached scan holds at most two 4 MiB windows;
  - a 64 MiB process budget caps all windows, and a scan that cannot get budget falls back to direct reads instead of blocking;
  - windows are cancelled and awaited on seek or Close, and their buffers are pooled.
- **D55-D/D2.** The verified stream seeds the memory and disk page caches, so the whole-object pass does not fetch again. This supersedes F23-P2 (deep-walk lookahead).
- **D55-F.** Serving manifest reads borrow descriptors from the pack FD cache. On 400 small GETs, opens fell from 437 to 42; latency did not change.
- **Cost map (DF54, raw/costmap; residue left for DF56+).**
  - A 1 KiB PUT writes 19.7 KB to the device, through 4.1 write calls.
  - A 4 KiB range GET reads 122 KB, because the whole chunk digest must be checked.
  - A 4 MB PUT reads its payload back once, which is the publication gate's check and is kept.

## Confirmation (real serve backend, netproxy shaping, independent loadgen and DF54 verify -deep on every lane; medians of 3)
| rule (frozen before each set) | h55, frozen CAND `56f2f272` | h55b, final engine |
|---|---|---|
| R1: every read back exact; incumbent verify -deep clean | PASS (72 receipts) | PASS (72) |
| R2 at 80 ms: recall ≤0.20 / restore -mode local ≤0.25 | 15.0/228.6 s **0.066** / 0.071 | 4.87/85.3 s **0.057** / 0.060 |
| R3 at 80 ms: verify -deep ≤0.50 | **FAIL** 0.974 (76.1/78.1 s) | PASS **0.170** (4.02/23.66 s) |
| R4 at 80 ms: tier move, scrub ≤0.90 | 0.742, 0.738 | 0.702, 0.701 |
| R5 unshaped: every lane ≤1.15 | PASS (0.74–1.05); with jitter, verify -deep **FAIL** 1.463 | **FAIL** verify -deep 1.256; others 0.57–1.01 |
| R6 at 80 ms: recall GETs ≤0.05x, verify -deep GETs ≤0.10x | 24/2606; **FAIL** 1280/3045 | 9/980; 14/783 |
| R7: peak RSS ≤ incumbent + 64 MiB | PASS (worst +55.2 MiB) | PASS (worst +41.9 MiB) |

- h55 is 317 MB, of which 82 MB is offloaded, more than the 64 MiB memory cache. The failure led to revision D2 (also seed the disk cache), which h55b confirmed. h55b is 31 MB offloaded, so it does not exercise eviction.
- A later development rerun on the h55 store, labelled as such, gave verify -deep 11.7 s and 36 GETs at 80 ms (DF54 78.1 s), and 7.9 s with jitter (DF54 47.4 s).
- The unshaped regression comes from streaming whole packs: the pre-D2 build was equally slow, so the disk seed is not the cause (raw/h55b/diag.log).

## Qualification
PENDING (filled at close)
