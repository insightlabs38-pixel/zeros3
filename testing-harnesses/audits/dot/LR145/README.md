# LR145: Bound a timestamp’s planning charge without padding stored data

**PROMISING, no engine change.** Charge a canonical manifest's maximum
fractional timestamp width to the planning ledger, not its current
nanos spelling. Both JSON and ZMF2 use variable-width time text;
ZMF2 is not a fixed-width timestamp control. Use 30 bytes for
UTC or 35 for the modeled nonzero offset forms; all other bytes
and record order are fixed. Stored content, flags, hashes and bytes
are not changed.

| Model observation | Count or bound |
|---|---:|
| Ordinary actual-byte cuts changed | 3 / 1,350 repeated comparisons |
| Intentionally knife-edge actual-byte cuts changed | 86 / 450 |
| Upper-charge cuts changed | 0 / 1,800 |
| Maximum modeled upper-charge slack / logical bytes | 0.0673% |

7,680 total model cells (including controls and initial epochs).
Ordinary 1 KiB rounding **still** changed boundaries and charged
up to 7.3% extra in metadata-heavy lanes. Data-only charging also
stabilized membership, but could ignore about a third of logical
bytes and reduced up to six batches in that lane. This is a cost
treatment difference, not a storage or compression gain. Reordering
the same immutable IDs still changed almost every modeled membership.

**Native witness:** 192 cells use the existing ZeroS3 next-fit/tail
planner and valid JSON/ZMF2 encoders, including non-UTC offsets.
52/176 repeated, deliberately near-boundary incumbents changed cut
positions; the upper-charge variants changed none. All 196,608
native manifests re-decoded to the expected timestamp and digest.
Largest charge was 5,248 B across each 1,024-manifest set,
under 0.018% of its modeled logical bytes. Pack count did not rise.

The bound assumes canonical RFC3339-style wire spelling and a fixed
time zone. Parsed time alone cannot recover the width of a permissible
imported spelling. A native integration needs exact on-wire length
(or trusted canonical encode provenance) without reopening all
manifests, and independent checks at the live development head.
Marketed GC gains, real SSD or storage savings are not claimed.

[Sources](SOURCES.md) · [Reproduction](REPRODUCE.md)
