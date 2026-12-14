# MA2864 — Standalone dense-coverage locator fence

Qualified patch for pinned `690e79c4`. Selects an in-memory prefix
fence and one account per file ordinal only for sorted inventories
of at least 4,096 files and at least that many opened-run descriptors.
The count screens work, not coverage. Full ID, tier, file identity,
index CRC and row counts still decide exactly which packs bind;
noncanonical order falls back to stock.

Five focused groups passed normally and under race, including native
split runs, same digest in two physical tiers, fallback eligibility,
stale run handling, and producer identity. The clean patch matched the
same exact physical pack tree and all 72 signed ranges in each run.
Both Linux builds passed and the patch reapplied with no fuzz.
[MA2860](../ma2860/README.md) and [MA2863](../ma2863/README.md) price the
scope: dense synthetic native fixture improved about 13–14% CPU;
partial coverage did not reproduce that speedup. The [default-million
holdout](../ma2869/README.md) reproduced 7% CPU and 8% wall savings
at 1.114M naturally persisted rows.

[Standalone patch](sealed-dense-locator-fence.patch) ·
[Byte proof](raw/byte-proof.txt) · [Builds](raw/build-artifacts.txt).

[MA2868](../ma2868/README.md) passed the additional existing native
locator suite, and the [connector restore proof](raw/connector-restore.txt)
reproduced the same engine blob directly from committed patch bytes.
