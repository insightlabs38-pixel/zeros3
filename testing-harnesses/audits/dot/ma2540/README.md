# MA2540: avoid re-allocating an already canonical digest

Extract exact stock normalization from sealed MA2527. It always
re-encodes the digest to lowercase, even when the input already holds
that representation. Compare a stack encode with exact byte equality
and a scan after successful decode that only re-encodes when uppercase
ASCII hex is present. Case controls use the exact underlying release
digests. Include equal decoded bytes, strings, length and invalid-input
error precedence. Method only; preserve validation and the full native
wire before selecting anything.

Result: all 48 arms preserved decoded digest, canonical spelling and
errors. The stack-encode candidate took ~45 µs per 658 lowercase rows,
vs 72–74 µs, allocated zero instead of 84.2 KB, and was faster than the
uppercase scan. In the mixed control it used 2.7 KB vs 84.2 KB; in the
all-uppercase control 42.1 KB vs 84.2 KB. These are method numbers.
Native signed qualification is separate (MA2542).
