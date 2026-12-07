# MA453: stream only the wanted bytes, verify the entire frame

On the selected DF49+MA451 baseline, a clipped coded frame writes to a private SHA-256 accumulator and only ORs the requested intersection into the unreturned result buffer. All bits are still reconstructed and hashed. Raw and fully requested frames use the existing paths. Boundary tests on an original translated nginx archive exercise interior and overlapping-frame ranges; perturbing a touched frame's expected digest returns **no** result. No format, hash, or authentication change.

Four reversed-order native binary runs read 27,648 exact 4 KiB ranges across three original release pairs, three basis layouts and two process-cache regimes. No fallback. Example medians:

| Served case | Stock allocated B/read | Clipped allocated B/read |
|---|---:|---:|
| Lua warm, 32 KiB basis | 701,332 | 600,169 |
| nginx warm, 32 KiB basis | 657,604 | 621,558 |
| zlib cold, 32 KiB basis | 1,860,980 | 1,414,442 |
| zlib warm, 32 KiB basis | 1,367,210 | 924,883 |

Allocation falls 9–15% on Lua, 2–6% on nginx and 23–35% on zlib. Elapsed benefit is not reliable across the whole matrix: the zlib warm 32 KiB case was slower in both ordering samples (+21% and +8% p50), even though its cold samples were faster. **Keep as verified but do not select broadly.** Test a fixed large-frame/small-range guard before recommending it. These are local single-reader timings, not physical media or signed HTTP.

Apply the included diff to the exact MA451 DF49 overlay only. Add LR234/LR236 and the MA453 boundary test, use the verified LR222/LR236 original inputs, then run `go test -count=1 -run '^(TestLR234AuthorityBasisRangeCost|TestLR236ZlibAuthorityBasisRangeCost|TestMA453ClippedFrameRetainsWholeProof)$' -v`. Compare in both process orders.
