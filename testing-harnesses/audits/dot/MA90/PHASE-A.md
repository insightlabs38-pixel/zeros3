# MA90 phase A: Component assembly and late footer behavior

14 actual Parquet input/mode cases reproduced the exact native recipe bytes, accounting, ordered component emissions and full file plus 56 slices. Comparison covers fixed, page, record and usual content cuts, forced explicit layouts, and the nested opaque fallback. All four positional/default sink-failure controls stop at exactly occurrence 17.

An actual wide indexed Arrow source emits 4,482 occurrences but only 68 unique components; dropping duplicate callbacks would violate the emitter contract despite unchanged content digests. Combined first candidate keeps the full ordered trace and trims 4.52 MB of cumulative allocations on this source, but extra per-chunk escapes need refinement. A one-read footer variant cut 1,029,044 source bytes and one request at identical full/slice output, but bypassed a late ReadAt error deliberately exposed by the local failure control. Keep it optional, not an unrestricted encoder default.

Next: remove the callback escape and bulk-copy contiguous ranges at the exact original stream cut positions; isolate effects and verify the selected artifact.
