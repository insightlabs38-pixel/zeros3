# DF122: native offline staging and sealed verification overlap

**Independent held experiment; no native production integration and no cumulative patch.** Owner DF135 pin `6a8f18084021014b79f5b379c56c77554baa746e`, engine blob `09f279f0e8ef237400e423185b922abaf96ff9e2`.

## Why and what was measured

DF122 already proves exclusive offline replacement before publication via `sealStagedPack` and `sameSealedPack`. It suggests overlapping the next batch's encoding with the previous batch's verification. This experiment runs those actual native calls, not an artificial delay. It deliberately excludes source-carry transport and online/racing publication. A carry-enabled version cannot simply share the stock `coldCarry.sealed` flag, restage counters, error vector or mutable compressor across independent goroutines. Those operations remain unchanged.

For each arm, the test physically stages and publishes hot source packs of 288 distinct 16 KiB records sampled at fixed positions across three authentic source revisions or three actual APK releases. Next it uses `stagePackWithin` and real `casReadExcluding`, with five planned 64-record (or smaller final) target batches. The candidate keeps only one pending immutable staged descriptor and seals it in a goroutine while the next native batch stages serially. It waits before launching another seal and joins before publishing any file. A seal failure stops before publication and removes staged paths. There is no reuse of a weaker integrity check. Both arms use exactly the existing seal, expected index entries, body proof, checked publication and a separate independent `verifyPackFile` after each publication. Each complete verified pack ID list must be identical across arms; ordinary native content lookup must also return identical source bytes. The source copy remains present, so the independent per-pack verification, not the subsequent lookup, establishes replacement correctness.

The test uses four matched ABBA trials for each of warm source, warm APK, raw source, dense-cold source and dense-cold APK. Go 1.27.0; GOMAXPROCS 2; maintenance workers 2. Dense-cold test sets `nativeColdLocal` only within the fixture. The actual physical storage prices are identical in all four runs of each family. Logs separate stage wall, unhidden seal wait, total wall and process CPU. Warm and cold runs took place separately, with CPU/GC variability; the isolated measured serial seal fraction bounds what this particular overlap alone can plausibly save.

## Results

All runs passed the identical pack ID, exact row, independent decoded-record and ordinary read checks.

| Family | Staged bytes (5 packs) | Serial wall | Overlap wall | Serial seal wait | Overlap unhidden wait |
|---|---:|---:|---:|---:|---:|
| Source warm | 1,635,324 | 1.345–1.581 s | 0.905–0.999 s | 34.8–37.3 ms | 6.60–6.88 ms |
| APK warm | 2,441,138 | 0.817–0.819 s | 0.662–1.257 s | 30.4–31.3 ms | 4.10–5.61 ms |
| Source raw | 4,738,576 | 12.7–13.8 ms | 14.4–123 ms | 3.66–4.12 ms | 0.320–0.334 ms |
| Source dense cold | 1,489,190 | 4.04–4.86 s | 3.22–3.26 s | 111.6–117.8 ms | 12.3–17.6 ms |
| APK dense cold | 2,384,999 | 2.73–3.41 s | 2.54–2.96 s | 98.3–105.8 ms | 9.93–17.7 ms |

For compressed packs, serial sealing was only about 2.2–3.8% of the measured wall time. Large apparent whole-stage savings in the source arms cannot be attributed to overlapping this portion alone; the stage CPU and wall themselves varied materially. The exact APK warm arm reverses on repetition. Raw sealing is a larger fraction, but both total overlap results are worse on these small batches, including a long stage stall. We therefore retain the implementation/evidence without claiming a durable wall-time benefit or moving production durability boundaries.

The next valuable lane would compare much larger offline source-carry-heavy batches, where stage is intentionally cheap and verified reads account for a higher fraction, with a separate verifier budget and explicit cancellation/ordered restage semantics. Preserve the existing comprehensive DF122 fault cuts before accepting any production change. No staging-budget relaxation and no trust in an unverified path.

## Reproduce

On the exact owner engine and Go 1.27.0, place the file from `code/` next to `zeros3.go`. Input layout `$ZEROS3_STAGE88_ROOT/wholetrace47/corpus/*.go.txt` and `$ZEROS3_STAGE88_ROOT/dex77-corpus/*.apk`; source and APK SHA-256 lists are in `raw/` (the first three sorted source revisions and all three APK files are used). All files are ordinary local test inputs, not executable artifacts.

```sh
go test -c -o /tmp/stage88.test zeros3.go zeros3_backlog_stage88_test.go
GOMAXPROCS=2 ZEROS3_MAINT_WORKERS=2 /tmp/stage88.test -test.v -test.run '^TestBacklogStage88$'
```

Both warm/raw and dense-cold focused tests passed. The prototype is intentionally not a production patch or a cumulative qualification.
