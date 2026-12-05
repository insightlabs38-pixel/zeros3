# MA64: Planner-cache codec and layout audit

**Verdict: EFFECTIVE for derived-cache storage and allocation; not a general planner speedup.** DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, zeros3.go lines 94,290–94,848. No engine code outside the independent patch files was changed.

| Native fixture | Encoded features, F → Q | Physical feature files | Total cache |
|---|---:|---:|---:|
| DF32, 28 | 403,090 → 356,187 B | 462,848 → 430,080 B | 1,073,152 → 1,040,384 B |
| text-wide, 480 | 3,384,335 → 2,990,929 B | 4,497,408 → 3,985,408 B | 16,629,760 → 16,117,760 B |
| ladder-wide, 640 | 4,599,897 → 4,065,649 B | 5,939,200 → 5,263,360 B | 21,979,136 → 21,303,296 B |

- **Separate storage experiment:** Q uses fixed-width 64-bit identities and preserves row order, zigzag position deltas and all non-hash fields. Each of 1,665 real captured F records shrank after ordinary DEFLATE (10.3–11.6% by fixture); several per-file savings disappear when rounded to disk blocks. Column-only varints were effectively neutral and grew the grouped total by 212 B. Fixed columns gave at most another 4.5 kB on any capture; keep the simpler interleaved encoding. Native cache plans/hits match in nine paired cold/warm runs. The entire cache shrank by about 3%, not 10–12%. Q is a separate disposable namespace. F and Q can coexist without a false hit; transition cost under a tight native cache budget is unmeasured.
- **Unchanged-format shortlist/layout:** 128-layout shortlist encode fell from 99,832 B and 145 allocs to 83,352 B and 16; decode 29,272 B/267 to 12,792 B/138. Layout decode at 2,048 rows used 269,336 → 94,560 B and 49 → 6 allocations. At 8,192, the cap deliberately leaves growth and the timing advantage disappears. On native warm runs selected code used 0.24, 5.98 and 6.92 MB less cumulative allocation across DF32, text and ladder, respectively. Initial whole-warm elapsed medians varied adversely (paired 1.15×, 1.30×, 1.10×); those are not treated as wins.
- **Independent hot kernels:** One-pass upper feature sizing was 18–33% faster on four captured record sets and allocated 56–67% less than stock; two-pass exact sizing often uses less memory again, but elapsed time is less reliable. The upper parameter allocates more than the wire needs; neither is included in selected/Q or measured in a full planner. The estimate key patch cut 2-base construction from 352 B/5 allocations to 80 B/1, with exact keys; empty-call elapsed rose by about 2 ns. Kept as an independent reuse candidate.

- **Warm-only follow-up:** Four reversed-order process pairs per wide fixture, with separately preseeded stores. Later calls had median paired time ratios text-wide 1.12× (0.94–1.23×), ladder-wide 1.10× (0.85–1.35×). The first-call ratios were text-wide 1.11×, ladder-wide 1.06×. Exact plan and work counts match, and the allocation decrease repeats. The later-call medians were 10–12% slower, so do not promote the combined same-format patch as a default. Retain the independent ablations for a narrower integration test.


The same-format patch passed exact wire controls and three pairs each on three fixture shapes. Working cache hits and changed-policy/member lifecycle match. DF32 matched all 20 applied records after reopen, including whole/ranged verification. The selected and Q root race subsets, codec races, both vets, independent single-file builds, exact patch replay and F/Q namespace isolation passed. The full root suite and live-store conversion were not run.

[Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Same-format patch](patches/selected.patch) · [Q storage patch](patches/fixed-native.patch) · [Native measurements](raw/cache-pairs.tsv)
