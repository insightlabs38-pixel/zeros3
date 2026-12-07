# MA383: Verify physically selective metadata repack

LR205's geometry suggested that retaining wide generation packs and selectively rewriting expensive debt might dominate aggressive segment splitting. Build 24 native generations over two descriptor shapes and two update patterns. Verify all four retained roots through original packs; choose sources with at least 40% dead record bytes and at least a 2:1 allocated-space ratio to the estimated replacement. Read and hash each retained source record through ZeroS3's native pack reader. Seal selected survivors into a new native pack, reload its footer and index, and verify every row and the complete retained page set again through the replacement locator.

| Update shape | Retained original allocation | Actual replacement allocation | Net reclaimable | Records rewritten |
|---|---:|---:|---:|---:|
| Compact, concentrated | 0.676 MB | 0.004 MB | 0.016 MB | 1 |
| Compact, scattered | 3.482 MB | 0.147 MB | 1.626 MB | 37 |
| Wider, concentrated | 1.188 MB | 0.008 MB | 0.029 MB | 2 |
| Wider, scattered | 6.513 MB | 0.360 MB | 3.539 MB | 84 |

st_blocks measures both source and replacement. The net column subtracts the entire newly written pack and excludes whole-dead packs already eligible without copying. Source packs and durable snapshot roots are never retired or removed in this test. The temporary replacement map simulates the post-transition read set and verifies it in full; these are reclaimed-space candidates, not measured disk release after deletion or crash-safe production enablement. Concentrated cases are too small here to justify eager rewrite; add an absolute minimum benefit alongside the ratio.

Follow-up: prove synchronized index publication, read leases, restart and fallback before authorizing any retirement, and replay a strict time/rate limit. Reproduce by using the MA380 ablation, the shared native geometry test and LR203's scoped helper test, then running go test -v -run '^TestMA383SelectiveNativeRepack$' zeros3.go lr202_page_geometry_test.go lr203_sealed_metadata_packs_test.go ma383_selective_page_repack_test.go.
