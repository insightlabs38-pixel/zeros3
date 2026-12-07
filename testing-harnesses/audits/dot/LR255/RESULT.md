# LR255: file-local releases expose recopy cost, not an online win
**Verdict: positive workload control; no patch.** Same eight pins as LR254, but native CDC streams each nonempty regular file separately, ignoring tar metadata. 17,757 files, 18,047 exact native record roundtrips, 93,136,163 plaintext bytes. Each file length and aggregate original tar hash are checked against the input control. Not a tar reconstruction scheme.

* Adjacent exact encoded-payload matches rose to 40.61%, 44.05%, 54.85% for curl; 26.54%, 70.01%, 43.60% for Lua.
* Both online carry placements again matched baseline in all 54 cells. A two-bucket split informed by future liveness was material but inconsistent: median total write gain zero, range −1.39% to +10.29%. It changed writes in 32/54.
* Best cell (interleaved, keep1, 2MiB, 25%): total writes 27,380,888 → 24,564,250 B, recopy 8,381,248 → 5,564,610 B and modeled staging peak 15,377,463 → 14,257,265 B. Retained-root pack visits 48 → 59 (+22.9%). These visits measure aggregate layout, not read latency.
* A carry splitter cannot move young records that have not been cleaned yet. The family key rarely creates groups within a whole-release pack; the two-observation flag does not distinguish most surviving carry. [LR256](../LR256/PLAN.md) tests grouping at first write by backward-looking features, including its locality costs.

[Native log](raw/native.log) · [Full compact grid](raw/grid.tsv) · [Receipt hashes](raw/receipts.sha256). Replay uses the [unchanged LR254 model](../LR254/lifetime_placement.py). This work prices independent records and immutable simulated packs, not real filesystem extents or native delta-recipe dependencies.
