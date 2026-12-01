# DF15 preregistration

Start at the verified DF14 closure `4361df1`. `main` stays at `2ac9cab`.
DF15 asks whether finer content reuse can coexist with the compression
efficiency and low metadata of large independently compressed regions.
This record was written after the development decomposition, the first
oracle catalogs and the first native MDN lanes in this file's commit.
The held-out families in `fixtures.tsv` were fetched and hashed but not
measured; their protocol is frozen separately in `FROZEN.md`.

## Hypotheses

1. Most of the fine-grained penalty is LZ window loss at record starts,
   not entropy coding or framing. Measure each fragment with and without
   its own preceding 32 KiB DEFLATE history.
2. Moving boundaries at a fixed record count cannot recover much of that
   window loss. Exact boundary selection over content-defined candidates
   is the bound for any cheaper model.
3. Coordinated segmentation across versions beats independently chosen
   boundaries, but remains far from native delta when reused runs are
   shorter than the break-even length of a separately stored record.
4. Delta is the representation that already reuses content inside a
   compressed domain. Its own compressed domain, the frame, is segmented
   by target span, not by what its DEFLATE program can use.
5. A predictor of boundary cost from crossing LZ matches can rank
   boundaries but will not reach exact selection quality across families.

## Registered experiments

- Decomposition per object at CDC scales 1–256 KiB: one stream, per
  fragment streams with full preceding history, independent native
  records, groups of 4 and 16, a generous pack-dictionary emulation,
  and per-record metadata. History deduplication at each scale, with and
  without history context, against native XD and context variants.
- A bounded exact oracle: candidate boundaries from CDC at five scales,
  local landmarks, format structure and verified match edges in both
  directions; coarse anchor-to-anchor and short fine intervals with
  actual record costs. Solve the joint MILP exactly with HiGHS; compare
  per-object DP without reuse, sequential DP with reuse, CDC baselines,
  one stream per object and native XD chains. Validate the solver
  against exhaustive enumeration on random small catalogs.
- Compression-aware boundaries: snap CDC boundaries within ±T/4 to the
  best content-defined candidate, by the model and by an exact chain DP.
- Delta frames: span, program-budget and exact DP frame plans priced by
  stored bytes and expected inflated program per point read.
- Native lifecycle (visible, snapshot, pruned) with signed reads for
  CDC, native delta, delta with the existing 512 KiB span knob, delta
  with a program budget, mixed planner with and without it, and a coarse
  concat segmentation lane.

Synthetic diagnostics isolate mechanisms only. Negative results are kept.
