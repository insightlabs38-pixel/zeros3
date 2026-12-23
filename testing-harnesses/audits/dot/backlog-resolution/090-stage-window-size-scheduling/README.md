# MA16: size-aware worker assignment inside native staging windows

**Held independent experiment, no production or cumulative change.** Exact DF135 owner and engine blobs `6a8f18084021014b79f5b379c56c77554baa746e` / `09f279f0e8ef237400e423185b922abaf96ff9e2`.

The stock native `stageRecordsParallel` claims records in sequence and retains a bounded prepared window of at most 64 records or 8 MiB. The independent prototype retains the exact window boundaries, compressor pool lifecycle, original append order, cancellation join and memory bounds. It only introduces a local claim list: descending logical size, either every eligible window (LPT) or only if its size spread is at least 4:1 (adaptive). Actual longest-processing-time scheduling with known execution durations has a classical optimality-ratio bound for independent tasks on identical processors ([Graham 1969, theorem 2](https://fanchung.ucsd.edu/ron/papers/69_02_multiprocessing.pdf)); logical lengths are not known processing costs, workers share I/O and memory, and results must not be inferred from that bound.

Three controlled record geometries each select 192 exact contiguous spans of authentic Go source revisions and public APK archives. Material is physically stored in native hot packs and read through verified native CAS, then staged under raw, static and dense LZRC record coders. Original first skew fixture accidentally asked for 512–1024 KiB pack records; native publication correctly refused the lengths, and the source/log are retained. Corrected final skew panels use the actual 256 KiB cap, 16 KiB ordinary records, larger 128/256 KiB records. Uniform geometry is 64 KiB. Six independently sealed target arms per family/coder (stock/LPT/adaptive/adaptive/LPT/stock), with actual 4 workers and GOMAXPROCS 4. Every result must have identical native physical pack ID, exact row order and decoded record digests. Cancellation of an owned stage is separately checked to join workers before returning.

Median of the two arm observations, wall time in ms:

| Record family | Coder | FIFO | Size LPT | Guarded |
|---|---|---:|---:|---:|
| Uniform | raw | 13.9 | 11.4 | 14.8 |
| Uniform | static | 424 | 496 | 475 |
| Uniform | dense | 1,241 | 935 | 1,091 |
| Tail skew | raw | 8.4 | 5.6 | 7.5 |
| Tail skew | static | 297 | 234 | 422 |
| Tail skew | dense | 559 | 400 | 639 |
| Interleaved | raw | 14.6 | 26.5 | 151 |
| Interleaved | static | 449 | 371 | 317 |
| Interleaved | dense | 810 | 1,172 | 742 |

The corrected stock and candidate physical packs are identical, and every focused corrected test passed. LPT shows an interesting tail-skew signal (dense 559→400 ms, maximum observed window median 194→138 ms), but the interleaved dense arm reverses, and expensive raw stalls under reordered access are unsuitable for a default. There is substantial measurement variability even in uniform guarded windows whose claim order remains exactly FIFO, so small improvements and reversals are not all causally established. The evidence does not justify changing production scheduling based on length alone. Native physical read locality and actual compressed-record work estimates, ideally with an independent foreground service panel, should decide a future claim order. No online policy, carry or publication proof change.

Reproduce with Go 1.27.0 and exact owner source. Use `ZEROS3_STAGE90_ROOT` holding the source and APK corpora (SHA-256 lists in raw; repo revisions and public releases documented by units 077/087). Copy test from code, run:

```sh
go test -c -o /tmp/stage90.test zeros3.go zeros3_backlog_stage90_test.go
GOMAXPROCS=4 /tmp/stage90.test -test.v -test.run '^TestBacklogStage90$'
```

No production implementation was altered; the prototype and all raw receipts remain replayable.
