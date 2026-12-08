# LR318: blanket bypass of verified disk fills loses at useful budgets

**NEGATIVE_WITH_EVIDENCE** for default bypass in stock DF55. 32-version scratch stores, signed loopback, 256 KiB memory cache, exact native Verify followed by process-local cache reset and six ordinary checked 4 KiB reads. 36 native Verify runs, 216 exact post-proof demand reads; two reversed affinity blocks with same-binary A/A.

| Disk budget | Stock verify bytes / GETs | Bypass | Disk writes stock → bypass |
|---:|---:|---:|---:|
| 4 MiB | 69.4–70.5 MB / 580–596 | 69.6–69.9 MB / 587–591 | 4,216–4,281 → 2,213–2,229 |
| 16 MiB | 57.5–58.6 MB / 411–427 | 67.4 MB / 553 | 3,491–3,558 → 2,075 |
| 96 MiB | 34.4 MB / 96 | 67.4 MB / 553 | 2,081 → 2,075 |

Bypass at 4 MiB reduced scratch-cache page writes about 47–48% at nearly equal network bytes, but was not consistently faster. At 16 MiB it added 15–17% network bytes, and at 96 MiB almost doubled them with negligible write savings. Foreground reads had identical results and GET counts (four at 4/16 MiB; zero at 96), so the tested bypass did not protect the hot witness. Preserve per-pin medians/raw rows; noisy loopback timing is not WAN performance. No changes to proof or default policy. See [modern mechanisms and access notes](SOURCES.md).

The surviving question is just a severe-undersizing policy (native 4 MiB signal), not a universal scan rule or focus on hits alone. Hold until independently reproduced on substantially different pack geometries, budgets and request mixes; avoid a fixed storage ratio derived from these three cells.
