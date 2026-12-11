# MA1236: qualify the conservative sized-window patch independently

Port only MA1231 mode 1: a clipped sequential scan obtains the smallest
128 KiB / 512 KiB / 2 MiB slab covering the actual fetch, or the original
full-size slab. Keep exactly the stock charge for the initial and next
window; do not touch GET geometry, in-flight admission or fallback.
Return a slab only to its owning pool after its request ends. Preserve
adjustable window-size controls (including sizes smaller than any slab).
Check the pure boundary grid, short and large real recalls, seeks,
cancellation, budget bound, streamed deep verification and exact signed
reopens. This is a native qualification, not an idle-retention or
mixed-foreground performance study; actual-charge policy stays separate.
