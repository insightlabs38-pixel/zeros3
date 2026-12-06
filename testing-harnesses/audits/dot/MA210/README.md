# MA210: Bound sealed journal verification scratch

**EFFECTIVE.** Use actual segment bodies to size each worker's digest
scratch, growing geometrically with a 1 MiB ceiling. Continue hashing
the complete file and validating its trailer, descriptor and index;
no changes to size checks, published data, worker ownership, or replay.

| Native shared open, four workers unless noted | Base heap → bounded | Median time |
|---|---:|---:|
| One tiny segment, checkpoint, one worker | 4.01 → 3.04 MB | 2.84 → 2.71 ms |
| 12 segments, checkpoint | 7.23 → 3.13 MB | 3.18 → 3.01 ms |
| 36 tiny segments, checkpoint | 8.13 → 4.04 MB | 4.63 → 4.48 ms |
| 36 tiny segments, full replay | 10.92 → 6.82 MB | 6.85 → 6.66 ms |
| 36 mixed segments, full replay | 23.68 → 19.98 MB | 26.74 → 29.23 ms |
| 1.52 MB segment, checkpoint, two workers | 6.14 → 6.14 MB | 11.56 → 10.41 ms |

All 2,880 open trials used exact descriptor identity, matching per-lane
inflation counts and 158,400 object checks. Four rotated rounds per
cell and variant, 10 opens each. Actual ext4, warmed. The cp=false
field in historical raw rows is printed after close, not the lane label:
filenames distinguish 0 (checkpoint adopted) and 1 (full replay).
Memory is Go allocation volume. No universal latency claim.

A same-open digest and index path reduces three Go allocations per
segment in many cells but did not hold a steady end-to-end advantage.
Preserve the fused/combined diffs as previews; the selected candidate
does not alter file handles or trust flow.

Exact-source seal round trip, concurrent seal, reopen proof, historical
compatibility and official DF45 identity passed under race (63.243 s).
Single-file standalone build, vet and zero-fuzz patch proof passed.
