# MA2058: entire region planner, with and without MA2053

Pinned stock `4074ce8cc838b1dfee37962979978d1adcefa1ea` vs MA2053 exact
standalone engine `ea18d054a80efd87d54ca1696aa1ecacad107056`.
Seeded actual curl and nginx release histories from MA1958. Each policy
runs with no persistent plan cache; stock/candidate ordering alternates
over three pairs. All 36 graph builds had byte-identical canonical option
graphs, 828 native encodes per curl lane and 684 per nginx lane.

| Family / policy | Median CPU ratio | Median wall ratio | Allocation ratio |
|---|---:|---:|---:|
| curl incumbent | 1.030 | 0.969 | 0.960 |
| nginx incumbent | 1.076 | 1.088 | 0.983 |
| curl alternate layout | 1.014 | 0.997 | 0.968 |
| nginx alternate layout | 0.846 | 0.851 | 0.958 |
| curl window dictionary | 0.948 | 0.946 | 1.000 |
| nginx window dictionary | 1.093 | 1.106 | 0.998 |

Ratios are medians of paired candidate/stock runs. The nginx incumbent CPU
regression was in all three pairs (1.62, 1.08, 1.08), while other lanes were
mixed. MA2053 is an exact, reusable audit patch, not a recommended all-lanes
performance promotion on this evidence. Allocation savings seen in the small
encoder screen are diluted in a real planner. Isolate copy-slice presizing
and try keeping the short-frame single-pass path before promoting a bundle.
