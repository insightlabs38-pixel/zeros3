# MA30: verified CAS ranges, SQLite and CAR

Scope: 2,078 primary DF33 lines (58329–60406), plus the virtual Concat range consumer and pack reader lifetime. Two cache-contract corrections and several tested alternatives; no persisted-byte, authorization or default change outside the audit.

| Finding | Evidence and decision |
|---|---|
| Declared lengths on verified cache hits | Ordinary data with an explicit, different expected size was accepted from last/preloaded caches. Standalone length patch adds the same check already used on uncached data. Stock regression fails; corrected paths pass. |
| Actual retained prefetch bytes | Replacing the same 16,384 B of native cached chunks incorrectly charged 32,768 B at the second insertion. Independent accounting patch preserves physical work and charges the actual resident bytes. |
| Exact CARv2 ranges | Lazy derived index plus header, range projection and sparse section geometry cut initial packed cold/warm/tail 4 KiB paired time 83%/74%/85%. Tail is a real index slice, not a payload request. CARv1 tail improved 66%; cold CARv1 results were mixed. |
| Right-sized virtual range scratch and borrowing | 4 KiB TAR ranges reduced allocation from 404.8/429.2 KB to about 269 KB in the broad candidate. Whole TAR fell from 85.6 MB to 57.7 MB allocated, with no stable whole-read speedup. The scoped candidate borrows only within virtual ReadAt and copies out before another reader call; same-pack reuse and refresh are tested. |
| SQLite node/page scratch | Whole SQLite allocates less, but timing is workload-sensitive; broad borrowed spans slowed some whole SQLite lanes. Keep isolated SQLite and virtual-only variants rather than treating a memory win as a broad upgrade. |
| Filter resident prefetch hints | Four verified records over seven repeats fell from 28 to 4 physical visits. Native duplicate CARv1 whole-read work changed only 8 / 8,174 chunks; no observed broad reason to alter speculative behavior by default. |

First matrix uses five alternating pairs across generated SQLite-shaped data, an actual SQLite 3.53.1 database, CARv1/CARv2 with 8,192 refs, and a packed 41.35 MB TAR. 25 native byte and physical-work receipts matched, 20 signed native ranges matched, and all durable format, digest and length contracts remain protected. Follow-up separates SQLite-only from virtual-only borrowing and eager CAR section checkpoints. Timings apply only to these fixtures and host; report paired medians, not service p95 or remote throughput.

Follow-up: parse-time CAR geometry held the gains (CARv2 cold −85%, warm −74%, all five pairs) without the first variant's cold-CARv1 penalty. Selective virtual-only borrowing retained the whole TAR allocation reduction: 85.6 → 57.8 MB. On the separate CPU-pinned whole test, selective TAR paired time was −4.7% (4/5); actual SQLite was +2.8% (2/5 faster), shaped SQLite −0.3% (3/5). The allocation-only SQLite arm remained within +2.5%/+7.1% paired whole time on those controls with lower B/op; these timings are not generalized. No remote or power-loss claim.

Qualification: 13 focused and eight race tests on the broad stack, valid-range fuzz with 44,073 executions, vet and single-file build. Selective passed additional signed/boundary checks, 11 real same-pack virtual reuse cycles and eight race cases, plus a separate single-file build.

Cumulative verification: the MA29 + LR19 + selective-MA30 stack matched all four prior bundle/stat receipts, all 25 MA30 object/range bytes, and the same native signed-range checks.
