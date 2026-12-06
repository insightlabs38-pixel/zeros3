# MA227: Guard the digest-only write path for large paged snapshots

**EFFECTIVE for bounded allocation; limited to existing paged mode
and at least 8,192 entries.** Keep the previous path for small
descriptors. [LR147](../LR147/README.md) showed that the exact CRC
and SHA can be computed from standard encoder scratch; native
publication showed that encoder-pool lifetime can reverse the gain.

Check page eligibility before computing the direct proof. Long headers
and entries unsuitable for pages take one flat encode. The emitted
page index, physical page names, portable snapshot, CRC and SHA stay
identical. Imported existing portable frames still use their original
bytes. Split-write implementations of Go's encoder retain an exact
legacy fallback. Validate the full limit before writing page state.

- **120 initial ext4 publications:** existing and cold page writes,
  empty descriptors, header/row fallback and an invalid timestamp.
  At 65,536 reused rows, forced-GC heap falls 127.28 to 110.58 MB;
  paired wall 1.115× with stock A/A 1.027×, so not a speed claim.
- **108 independent normal-GC publications:** at 2,048 rows the
  unguarded candidate is **1.444×** wall and **3.55×** cumulative heap
  (A/A .972× and 1.00×). Larger shapes have mixed live-pool effects.
  Preserve this result; the exact patch keeps stock below 8,192.
- **216 steady same-mode timed publishes:** nine independently
  launched processes, mode order rotated. At 65,536 rows, paired
  wall .997× vs .885× A/A; paired cumulative heap .610× vs .671× A/A.
  These warm controls are noisy; the easier-to-interpret heap result
  is the missing copy in the forced-GC comparison.

The exact gated source is
`e942567b869dd8c1da4c660593841f67be33feb3a0b88d6d5473fb0382b7c4b8`.
Nine focused native cases and eight race cases passed; optional physical
scale skipped in the normal panel. Standalone build, vet and zero-fuzz
reapply passed. See [REPRODUCE.md](REPRODUCE.md). Do not
claim storage savings, new mode defaults, or whole-engine speedups.
