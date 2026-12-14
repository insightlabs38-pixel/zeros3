# MA3228: Prove only the fresh authority pin, no fallback reread

If the MA3215 holdout supports it, test a cleaner point-proof variant:
route exactly as before, load the proved root exactly once, and take
direct binary pieces only for a fresh base-free depth-zero pin up to
16 pieces. For every other shape, seed the existing walker's cache
with that very root before invoking the unchanged closure walk. No
third root read when shape changes; no global Verify/GC changes.

Use the corrected missing/short CAS fixtures, signed Copy/Restore,
actual delta shapes, and a controlled test switching shape between the
routing and proof loads. Preserve error identity/order and directly
measure native A/A. Stamp a patch only if the bounded candidate earns
it; keep both normal/race lanes, both Linux builds and exact inverse.
