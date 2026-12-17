# MA4616: packed repair survivor tail on ext4

Sixteen real native packs, each containing 64 tiny manifests, and the
same 16 or 256 survivors in either contiguous or scattered pack
positions. The old and replacement copies of every survivor matched
their native record bytes and SHA in ordinary and race tests.

| Survivors | Loose blocks | Old packs needed | Dense new blocks | Old + new |
|---|---:|---:|---:|---:|
| 16 scattered | 65,536 | 393,216 | 8,192 | 401,408 |
| 16 clustered | 65,536 | 24,576 | 8,192 | 32,768 |
| 256 scattered | 1,048,576 | 393,216 | 98,304 | 491,520 |
| 256 clustered | 1,048,576 | 98,304 | 98,304 | 196,608 |

With 16 scattered survivors, keeping old packs uses six times as much
space as the same loose files. At 256 clustered survivors, rewriting
cannot improve final block allocation, and briefly doubles it. Hence
there is no unconditional packing or rewrite recommendation. Old
pack release eligibility is priced, not applied to the live store.
