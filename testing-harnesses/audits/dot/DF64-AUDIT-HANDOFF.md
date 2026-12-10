# Reusable DF64 audit handoff
Pinned engine: closed DF64 commit `3089901d308b78e293f0abfff2a24fd3626db12c`, source blob `ad9afa57e2e55ac025a9e11593dc69d628a9de5d`. Only `audit/dot` is written. None of these changes were applied to the development branches.

| Artifact | Evidence and use |
|---|---|
| [MA925 CAR stack](MA925/RESULT.md) | Clean four-change bundle, one producer stamp. [Actual signed holdout](MA929/RESULT.md) across 3,808 ranges: 50–54% lower wide warm CPU; 84–86% lower on fresh typed-cache body ranges. No disk-cold claim. |
| [MA943 Git stack](MA943/RESULT.md) | Clean Git ingest and replay exact compatible bundle. [Native constructor](MA940/RESULT.md) isolated inflater reuse (17–44% lower CPU, 61–80% lower allocations for three release packs); [signed replay](MA926/RESULT.md) isolated exact per-piece length and copy removal. No combined speedup claim. |
| [MA949 ZIP cap](MA949/RESULT.md) | Exact independent terminal STORED cap, >=256 KiB only. [Signed holdout](MA945/RESULT.md) read 4 KiB rather than 3.41 MB of canonical bytes in the wide early lane. Keep DEFLATE/raw and small entries unchanged. |
| [MA948 Git manifest parse window](MA948/RESULT.md) | Independently qualified, large native manifests only. Original logical budget and regular Resolve path preserved. Keep it separate pending broader source holdouts. |
| [MA950 bounded Git copy scratch](MA950/RESULT.md) | Independently qualified, no discard shortcut. [Incremental parser evidence](MA942/RESULT.md) above inflater reuse, not combined ingest timing. |

Each patch includes a separately generated stamp; don't combine stamps. Apply non-stamp hunks against the exact pinned engine, regenerate one identity, and rerun the relevant accepted race/byte/standalone proofs. No claim that unrelated current development branches can apply these byte-for-byte. See [CAR analysis](DF64-CAR-REVIEW.md) and [Git analysis](DF64-GIT-REVIEW.md) for held controls, precise scope and earlier work.

## Follow-through after the initial handoff

- [MA954](MA954/RESULT.md) directly measured the qualified ZIP cap in signed native requests against compacted local pack files. On a wide 4 KiB case, filesystem pack reads dropped from 129 to one (8,412,844 to 16,772 bytes); 480 timed replies were exact. This is not a cold-device or network benchmark.
- [MA955](MA955/RESULT.md) isolates the optional Git manifest window from combined-process carryover. Two manifest replay holdouts used 22%/14% less median CPU; explicit-file slowdowns did not reproduce consistently. Still optional.
- [MA957](MA957/RESULT.md) found stable allocation savings from skipping worker goroutines only in warm raw/STORED fanout. [MA958](MA958/RESULT.md) measured the separate one-segment buffer-borrowing experiment. Neither result should be added to the MA954 timing.
- [LR-ZIP-ORDER](LR-ZIP-ORDER/RESULT.md) rejected reordering normal archives, and [LR-ZIP-BOUNDARY](LR-ZIP-BOUNDARY/RESULT.md) reports the read-amplification/space tradeoff of changing chunk starts without changing canonical bytes. No ZIP layout recommendation.
