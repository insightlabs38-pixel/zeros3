# MA38 reproduction

Linux/amd64, Go 1.27.0, GOMAXPROCS=3. Keep scratch on a writable disk filesystem with several GB free. The Git SHA and exact root source hash are checked before copying Go source or applying a patch; the original audit branch source is historical. No checkout or reference will be changed by the script.

```bash
bash /path/to/MA38/code/run.sh /path/to/zeros3-repo /scratch/ma38-empty
```

The script builds independent stock, direct, JSON reservation, timestamp staging, and oversized-segment publication baselines and patches. It restores the three upstream small golden fixtures and verifies the published Zstd archive digest before pulling a short tar member into memory, without extracting/executing files. Each trial alternates lane order. Runtime metrics of the prescored preflight before the fixed zero-row representation were not used.

The primary data are local wall-clock ns/op, bytes/op and allocations/op. The cold native lane bypasses only the manifest-object cache and verifies the exact persisted body's journal-bound SHA; host page cache is deliberately populated. Whole/range HTTP proof is separate and is **not** a throughput measurement. Data files under `raw/bench` preserve five pairs and the dedicated repeated stock comparison for the final JSON revision. Go benchmark-control wall variance is shown in min/max.

To re-run composed qualification, use an independent checkout of the same DF38 SHA, apply `patches/combined.patch`, overlay `code/{manifest,publish,ma8_probe}_test.go` into the Go test package, and copy the three `LR27/code/*_test.go` files into that package with a distinct `lr27_` prefix. Set `MA38_FIXTURE` to the checked Zstd archive and `LR27_CORPUS` to the acquired fixture directory (including `manifest.json`, see LR27 reproduction). Execute `bash /path/to/MA38/code/qualify.sh /scratch/zeros3`. Keep standard race and standalone build proof separate from scored time measurements.

The same-binary oversized-write control is not a production patch. Run `MA38_FIXTURE=/scratch/ma38-empty/fixtures/zstd-1.5.7.tar.gz bash /path/to/MA38/code/toggle.sh /scratch/ma38-toggle` inside the scratch `source/publish` lane after the main comparison. It adds a local experimental flag, then runs both arms from the one executable. The flag affects the >64 KiB fallback only; 40 KiB written by the same code is the timing-noise control.
