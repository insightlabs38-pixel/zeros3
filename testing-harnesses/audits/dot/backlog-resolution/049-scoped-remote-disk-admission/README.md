# Scoped disk-cache admission for native remote verification

Exact owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e`. Unit048 found concurrent cache displacement from both reachability scan seeds and whole-object verification fills. Earlier seed-only admission controls were insufficient. This candidate changes **persistent disk-cache admission**, not the remote data or its validation, for precisely those two producer paths.

- Verification seed pages and private whole-verification reader handles, including their planned prefetch and readahead, take spare disk capacity without evicting existing files or exceeding the existing filesystem room floor. Normal demand and normal prefetch retain stock behavior.
- Pending pages keep the same identity, ready channel and deduplication. A normal demand joining the pending page atomically promotes its class. If it joins after a cold offer was declined, the fill owner detects that promotion under the same acquisition lock before publication, attempts ordinary disk admission outside the lock, then publishes. New deterministic late-join and concurrent tests exercise this behavior.
- No global cache freeze or new switch. The in-memory eviction policy is unchanged. The transport priority and all existing remote range, cache identity, CRC, record verification, refetch and invalidation behavior are unchanged. The page cache remains disposable; this is not a bypass of the underlying verification.

## Matched native owned loopback fixture

Twenty distinct 1.2MB objects, 8MiB disk page cache and 2MiB memory cache. Warm four-object hot set, exact deep verify, exact re-read; then rotate hot set to another four objects, run deep verification concurrently with four demand passes, and read the hot set again. Same fixture on rolling28 stock and candidate, three repetitions per arm. All reads and both deep verifies pass.

| Measure | Stock range | Candidate range |
|---|---:|---:|
| First verification GET bytes | 48,031,336 | 39,703,628 |
| First verification disk writes / evictions | 2,920 / 38 | 215 / 0 |
| Following first hot set GET bytes | 3,603,708 | 0 |
| Rotated concurrent verify + demand GET bytes | 52,858,480–54,038,128 | 39,725,104–39,775,276 |
| Rotated concurrent disk evictions | 41 | 0 |
| Following rotated hot set GET bytes | 2,402,472–4,805,420 | 0 |

Warm reads are zero network GETs in both arms before verification. Candidate deep verify fetched 17.3% fewer bytes in this workload and left no subsequent network refetch for either hot set. Disk write counts are logical cache slot writes; this is not a calibrated device-write or WAN-latency result. The candidate does not address memory-only cache churn or general-purpose file-level heat ranking.

## Qualification

Exact independent patch applied cleanly to DF135, engine blob `655c88350958f92baa7f9b222217b78649a29a88`, patch SHA-256 `0c85ee0ebf20be2fab0ce8723b773dcd55cddf4d5db120ac169615d05d157a6d`. Four focused native unit cases, including deterministic actual concurrent promotion, passed in both modes. Targeted Go race run: 12 passes (four cases x three repetitions), no races reported. Independent ordinary lane: 17/18 pass, existing DF80Readahead/random asserted one read-ahead window instead of zero. Outer-retire lane: 18/18 pass. The same existing random subcase failed 10/10 isolated repetitions on unchanged DF135 owner and 20/20 on unchanged rolling28 baseline, which establishes it as an existing deterministic fixture failure in those runs. No existing assertion or policy gate was weakened. All other named remote lifecycle, deep verification, readahead, disk quota and hedge controls passed in the focused lanes.

Initial variant A (without late-promotion handling) was already effective, but had a possible admission timing gap for a foreground join; retained as a prototype only. Current variant B includes the promotion fix and the matched rotating/concurrent fixture. The exact independent test patch and lab fixture are supplied. Reproduction: apply changes.patch to pinned owner, copy code/zeros3_df98lab_test.go beside the root tests, compile `go test -c -tags df98lab`, select `TestBacklogDF127RemoteVerifyCache` and `TestBacklogRemoteCold.*`. Targeted race: `go test -race -c -o race.test zeros3.go zeros3_backlog_remote_admission_test.go`, run those four cold tests. No full gate or cross-provider claim.
