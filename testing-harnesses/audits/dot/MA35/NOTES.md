# Reuse notes

- Keep the ordered complete packUsage result as the compatibility boundary. Selection-only tests can miss lost manifest fields or a changed hotter/older primary.
- A pack containing no preferred location for a live digest is not the same as a pack with no copies of that digest; the engine deliberately re-derives destructive work from the selected pack and marked digests. Do not broaden this patch to destructive operations before proving those independent invariants.
- Compressed or compacted on-disk lookup needs its own native I/O experiment with sequential-vs-point I/O, cold and cached data, CRC/identity validation, and bounded memory. Today's sparse guard explicitly refuses those states.
- Broad density sweeps are screening. Conservative admission and actual retained fragments are the two transferable results. End-to-end pass timings are not qualified.
- The candidate applies cleanly to closed DF38 and passed a three-test smoke there; complete native and race qualification in this batch belongs to DF37.
