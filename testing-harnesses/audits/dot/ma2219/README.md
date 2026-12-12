# MA2219: Larger exact offload plan holdout with stable observation order

Two 192-key stores (shared and fanout), three generations and a middle snapshot per store; normal cold repack separates live metadata from offloadable data. Typed observation preserves the same sorted root traversal as MA2218. All 56 dry runs match the same exact report, ordered members, and cohort digests. Each fixture plans 12 actual packs.

| Arm | Shared allocation / wall | Fanout allocation / wall |
|---|---:|---:|
| binary liveness only | 0.839 / 0.757 | 0.816 / 0.787 |
| ordered typed observation only | 0.791 / 0.794 | 0.795 / 0.846 |
| both | 0.631 / 0.668 | 0.611 / 0.679 |

Paired medians. Both arms versus stock allocate less in all seven pairs on both cohorts; paired wall improved 7/7 and 6/7. This is a planning pass with stock wall medians around 4 ms, not upload timing or an assumption about production scale. MA2223 contains the integrated qualified changes, not the instrumentation.
