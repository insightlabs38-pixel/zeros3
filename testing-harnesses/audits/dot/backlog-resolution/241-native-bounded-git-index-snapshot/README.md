# Bounded exact snapshot for native manifest-backed Git index analysis

**Accepted narrow independent patch**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Exact candidate 531032f10e95ccfad0e62e39b7f8e0f86ca00704. Successor237.

Only index inputs whose source is the native per-request manifestReaderAt and whose exact size is at most 256KiB and comfortably within the remaining inspection budget may use the private snapshot. Its full bytes must match the object SHA-256 committed by the native manifest. Logical parser inspection charges remain unchanged, including all repeated validation and section reads; every private snapshot ReadAt checks the original Store stopping condition. Unknown sources, oversize/near-budget inputs and failed reads or digest mismatches remain on the ordinary verified source path. Pack analysis, native parser, section geometry, sort, offset and checksum checks, representation format and final proof unchanged. No assumption that an arbitrary mutable ReaderAt can be cached.

Actual native production encodeGit call and unchanged reference magic+encodeGitIdx path, six rotated pairs on valid generated/hiredis/zlib/Redis indices (actual public acquisitions pinned in237). Normal PUT, native exact manifest source, unchanged representation root and logical budget, independent full byte reconstruction proof on every trial. Four additional concurrent independent native plan invocations per case and native deep Verify. Final narrow normal, compiled DF45 producer identity and focused race across all four cases pass; exact native source map/identity/replay.

| Native index bytes | Exact logical inspection bytes | Median ms stock/narrow | Total allocated bytes stock/narrow |
|---:|---:|---:|---:|
| 4208 | 12156 | 0.117/0.056 | 353720/357416 |
| 80564 | 230316 | 0.817/0.401 | 512392/456744 |
| 132364 | 378316 | 1.011/0.722 | 624336/758608 |
| 1976668 | 5647756 | 17.002/15.388 (both existing path) | 2747520/2747520 |

The independent broad 2MiB reference (exact source retained) had stronger large-index wall result12.75→9.70ms but allocated4.58→6.53MB. Narrow default avoids that additional large memory; small inputs retain significant stage latency improvement, allocations variable (including +134KiB on 132KiB lane). Large control unchanged in source; observed wall difference is host variation. No claims about actual physical disk bytes or whole authority optimization speed. Bound is on optional snapshot only, not object acceptance. Exact valid-content SHA and resource/parser contracts remain.

Reproduce with native.patch and included tests against exact owner, Go1.27 GOMAXPROCS=2, ZEROS3_BACKLOG_237_ROOT/EXTRA matching recorded fixture hashes. Run TestBacklogGit241Native and TestDF45ProducerIdentity, plus focused -race TestBacklogGit241Native. Broad source remains reference, no cumulative work.
