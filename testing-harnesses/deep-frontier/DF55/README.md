# DF55 · I/O convergence and correctness

**Verdict: PENDING** (filled at close).

DF55 started from the DF54 close (`cab7cb4d`, engine `dd7524ab`) and the audit evidence F22–F24 (`audit/df-f7-f14` @ `50ec6ae2`, read only).
All numbers below come from real `zeros3 serve` processes and signed HTTP, unless a line says it is a unit test.
Pins, claims, frozen rules, commands and identities are in [LEDGER.md](LEDGER.md); opportunities and next experiments are in [IDEAS.md](IDEAS.md).

## Correctness: things that destroyed or misreported data (all reproduced on DF54 first)
- **D55-V, F24-001 HIGH and the same class.** Dispatch ignored query parameters. Driven by boto3 1.35.36 against DF54:
  - `DeleteObject(VersionId=<old>)` deleted the *current* object, and the loss became permanent after keep-versions-0 passes.
  - `GetObject` and `HeadObject` with a version id served the current bytes.
  - `PutObjectTagging` replaced the object's bytes with the XML tagging document, and `PutObjectAcl` replaced them with 0 bytes.
  - `DeleteObjectTagging` deleted the object.
  - `DeleteBucketCors` deleted an empty bucket.
  - `PutBucketVersioning` reported success.

  Now `refuseUnsupportedQuery` refuses these before any state is read or changed:
  - a malformed query, an empty or repeated `versionId`, or a non-`null` one: 400 InvalidArgument;
  - an unimplemented subresource, or `partNumber` without `uploadId`: 501 NotImplemented.

  `versionId=null` still names the current object. This is not S3 Versioning support.
- **D55-D, a new defect.** `verify -deep` proved offloaded records against the remote page and disk caches. With the cache warm and the remote payloads damaged, it reported only 4 of 6 damaged records; the cold control found 6 of 6.
- **Operability (F24).**
  - 004: offline gc and repack exited 0 after a failed seal. They now exit non-zero.
  - 005: running out of descriptors was reported as "manifest unavailable or corrupt". On a real server limited to 16 descriptors it now returns 503 SlowDown (177/180 requests).
  - 006: a retried backup release is recognised, and the registry is left unchanged.
  - 008: abandoned pack staging files are removed at owner open.
  - 003: with the free-space floor off, a full filesystem wedged deletes and maintenance. A 2 MiB space ballast fixes it: on a 32 MiB tmpfs, DF54 completed 69 of 507 deletes and stayed at 0 B free; DF55 completes 475 of 475, keeps accepting writes, and gc reclaims the space.

## Data movement
- **D55-R scan windows** (F23-P1, rebased onto pack format 2 and bounded). Uncached sequential reads of an offloaded pack (recall, restore -mode local, tier move, scrub, verify headers) now use 4 MiB ranged windows, at most 2 per scan. A process budget of 64 MiB caps them; a scan that finds the budget spent falls back to direct reads and never blocks. Windows are cancelled and awaited on seek and Close, and their buffers are pooled.
- **D55-D deep proof.** Each offloaded pack is streamed once from the object through `verifyPackFile`. A chunk with a copy in a pack that passes counts as proven. A pack that fails has its cached pages dropped, and its chunks are re-read and reported one by one. The verified stream also seeds the page caches for the whole-object pass. This supersedes F23-P2.
- **D55-F.** Manifest reads on the serving path reuse the pack FD cache: 400 small GETs made 42 opens instead of 437. Latency did not change measurably.
- **Cost map (DF54, raw/costmap).** These costs remain, and belong to DF56 and later:
  - a 1 KiB PUT writes 19.7 KB to the device;
  - a 4 KiB range read reads 30x that, because the whole chunk digest must be checked;
  - a 4 MB PUT reads its payload back once (the publication gate, kept on purpose).

## Confirmation
PENDING

## Qualification
PENDING
