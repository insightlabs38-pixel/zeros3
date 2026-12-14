# MA2888 — Candidate reuses validated group read buffers safely

Compared native extraction logic across genuine sealed DF91 groups
with controlled simulated deciding frames. Full scanner and CRC
checks ran in both arms. All selected frame bytes and order matched
identically, including after scratch was overwritten by later groups.

At 1%, 10%, and 40% selected live-frame controls, reused scratch
CPU was 0.607×, 0.582× and 0.752×, and allocation was 0.537×,
0.558× and 0.626×. Baseline retained 23.3 MB of file backing
capacity while the candidate retained per-group arenas plus about
1.46 MB scratch. At 10%, backing was about 3.1 MB including scratch.
These are exact backing capacities in the repeated-victim kernel,
not whole-process RSS or compaction metrics.
[MA2893](../ma2893/PLAN.md) applies the same ownership to real tomb
retirement and native compaction on ext4.
