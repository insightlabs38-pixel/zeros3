# LR165 complete: lifetime grouping controls the manifest packing break-even

**PROMISING boundary, no default.** Start from MA272's actual ext4 observation: moving more immutable manifests from loose files to one pack trims about 2.2% initially, but leaves 3.88× as many physical bytes after 80% version expiry plus ordinary GC. Explicit repack makes the larger-cutoff footprint slightly smaller again, while writing about 5.28× as many replacement pack bytes. Model different lifetimes before treating initial file count as a storage win.

360 discovery and 576 held-out cells model packed cohorts of 8/32 records, page rounding and finite rewrite at a below-60%-live threshold. Widths/survival patterns and classifier errors vary on holdout. All samples compare a 192 KiB policy to 64 KiB under identical creation and lifetimes. None measure latency, filesystem fragmentation, authentic prevalence or SSD writes.

| Holdout placement | Initial median ratio | After GC | After optional raw carry |
|---|---:|---:|---:|
| Arrival order | .988× | 2.487× | .991× |
| Correct lifetime tag | .987× | .988× | .988× |
| Tag with 10% independent errors | .988× | 1.672× | 1.099× |
| Tag with 25% independent errors | .987× | 2.024× | 1.008× |
| Tag with 40% independent errors | .987× | 2.332× | 1.001× |

For held-out arrival cohorts with nonzero low-cutoff writes, the larger threshold needed median 7.42× the model rewrite bytes; cases with zero low-cutoff writes remain in the raw table. An oracle can eliminate most dead sharing but a modest misclassification rate can erase its physical advantage. Low-cost improvements should seek actual retain-forever/expire-together hints or small placement cohorts, then qualify the real native read/write/retained-byte tradeoff. Discarding bytes inside sealed packs is not compatible with current whole-body SHA identity and repair; no engine patch here.
