# DF5 checkpoint

Status INTEGRATED, research branch. The [report](README.md) preserves the
two repair outcomes and the scope of the new capability.

## Contribution

The offline scoped mode derives repair candidates from canonical live
metadata and the committed authority graph. It can preserve a damaged
compiled plan through exact physical recovery, or prove an exact logical
replacement from a locally verified or signed scoped source. Its
structural-first order avoids fetching obsolete CDC fallback data.

## Evidence

- The complete eligible confirmation matrix covered all three compiled
  variants on libarchive and libyaml, independently downloaded twice.
  Both scoped orders passed all 96 eligible arms. The incumbent left
  24 of its 48 cases unreadable after reopen.
- With a matching libarchive peer and a missing bit-patch root,
  structural-first repair transferred 14,440 B and wrote 16,384 B.
  The successful digest-first control transferred 5,463,933 B and wrote
  5,707,776 B. The smaller libyaml pair confirmed the mechanism.
- At 8,192 native aliases the memoized exact walk took about 126 ms and
  allocated 36.5 MB versus 305–306 ms and 124.2 MB for the per-root walk.
- Two-base testing found that successful logical replay can skip a
  damaged declared input. Full recovery checks cover that closure.
- A concurrent serving lock refused offline scope. Process cuts, stale
  generation, signed stream refusals, exact retries, focused race
  qualification and the single-file build passed.

Libexpat exceeded the compiled input cap in all fresh runs. The new
mode refuses cases without a verifiable canonical generation and named
peer identity. It carries an explicit recovery cost and resource
envelope and keeps older format and signed-digest behavior available.
