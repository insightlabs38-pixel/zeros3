# MA1807: skip the projected-index patch after whole-pass evidence

DF79 on a real 32,768-record sealed pack. A native object refers to the live subset. Compare the original condemnation reread with MA1804's compact projection guarded to large packs with at most 1/16 dead records; 50% dead is deliberate unchanged fallback. Three alternating pairs per setting. Full native maintenance, inode/pack retirement, and ordinary signed byte ranges after reopen. All 36 checks matched, and retired pack, copied record, and written byte counts were identical.

- Sparse (5% dead): median whole-pass allocated bytes 128.40→126.07 MB, a ~1.8% difference. One paired arm actually rose. Median elapsed time 193→205 ms, with significant outliers.
- 50% dead: the fallback used the original path and receipts showed similar allocation/time noise; no broad claim.
- The helper-only ~30% savings from MA1804 do not justify shipping a new full pack reader. Keep the exact experiment on this branch only. Profile the actual large-pack maintenance allocations rather than optimizing the reread further by guesswork.

Reproduce: apply MA1804's generator and then this guarded variant of MA1805's generator to pinned disposable source, gofmt, add this root test; `go test -short -v -count=1 -run '^TestMA1807LargePackCondemnOnline$'` via ext4 **GOTMPDIR**.
