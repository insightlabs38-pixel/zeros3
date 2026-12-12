# MA2138: Exact-size reads during initial group load

Four native arms compare stock, offset-aware scan, exact-size allocation, and both together on one sealed and one unsealed authority group from the same release-derived curl fixture. Compare the entire native entry/index map, absolute offsets, seal state and close/reopen content. Seven rotated pairs use 25 group loads/arm.

For the ordinary unsealed group (526,416 bytes; 235 frames), exact-size alone uses 51.1% of stock allocated bytes and median paired CPU/wall of 43.3%/42.5%, all seven pairs. Adding the offset-aware scan does not reduce allocations and produces nearly the same wall in this fixture. All arms preserve the sealed fast path (1,068,289 bytes; 469 frames); allocation is flat and timing mixed. Exact-size only is selected for full-store verification, not a header-offset suggestion or an unconditional allocation for oversized groups. These are group-loader timings, not cold-disk or full-store/open-to-first-read timings.
