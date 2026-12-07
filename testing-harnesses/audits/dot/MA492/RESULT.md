# MA492: real wide allocation savings, CPU not yet a selection
**Hold as reusable patches.** Four sources (canonical, MA491 solo, MA488 pointer plus MA491, MA488 pointer), mirrored process order. 30,720 exact native 4 KiB reads across five admitted DuckDB files, with identical input SHA, native representation ID and recipe SHA across all sources. The 561-column Zstd file remains excluded by the unchanged synchronous budget. All eight process runs passed their exact checks. The measured warm OS-cache workload touches head, interior, tail and dispersed offsets, not standalone data parsers or remote storage.

| Columns / codec | MA491 solo Δ B/op | MA488 pointer Δ B/op | Combined Δ B/op | Combined process CPU deltas |
|---|---:|---:|---:|---:|
| 16 / plain | +0.4% | −0.7% | −1.0% | +4.9%, −3.7% |
| 16 / Zstd | +0.2% | −0.1% | −0.1% | −14.3%, −12.6% |
| 128 / plain | −1.3% | −6.5% | −8.2% | −5.4%, −2.8% |
| 128 / Zstd | −0.8% | −3.4% | −3.9% | −31.2%, +5.9% |
| 561 / plain | −3.0% | −13.6% | −18.0% | −13.2%, +1.5% |

Allocation deltas are the geometric mean of matched process median ratios with ordinary GC; the two CPU ratios are shown separately. The standalone compact variant reduces bytes ~3% at 561 but has a wide no-GC CPU increase of 8.7–19.2% in both processes. The combined alternative removes an additional ~4.4 percentage points of bytes versus canonical over MA488 alone, but its 561 ordinary CPU win does not replicate. Strong 128-column Zstd timing movements are not isolated enough to attribute to layout. No universal speed claim.

Synthetic continuity checks (not independent authentic corroboration): width 1,024 under ordinary GC and four clients, combined median CPU goes 293→250.5 ms per 256 reads with 277.1→232.0 MB allocated. At widths 16/128 conditions vary, and candidate ordering differs between ordinary and forced-no-GC runs. Retain [MA491 diff and source hashes](../MA491/PATCHES.md), not a canonical change.

[Summary TSV](raw/summary.tsv) · [Recompute](code/summarize.py) · [Raw logs](raw) (`base64 -d file.gz.b64 | gzip -dc`). [MA493](../MA493/PLAN.md) targets header duplication independent of the object layout; [MA494](../MA494/PLAN.md) profiles source phases.
