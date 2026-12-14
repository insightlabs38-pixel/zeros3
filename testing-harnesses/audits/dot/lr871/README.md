# LR871 · Adjacent releases rarely share cold snapshot proofs uniformly

The current owner built and fully walked real metadata pages over six
SHA-256 verified release archives, two independent page-boundary keys
per pair and each version proved in each seed. Every row round-tripped
through the owner's tree decoder with its exact path, size, and SHA.
Manifest IDs and ETags are deterministic surrogates over actual path
and content, not a measurement of manifest ingest or production time.

| Pair | Current rows with same path and content | Shared proof bytes vs reading both |
|---|---:|---:|
| curl 8.23.0→8.24.0 | 1,802 / 4,574 | 0–0.80% |
| libarchive 3.8.8→3.8.9 | 1,378 / 1,683 | 2.77–3.29% |
| CMake 4.3.5→4.3.6 | 29,105 / 29,126 | 48.03–48.78% |

On CMake one bounded proof cohort could avoid physically rereading
2.45–2.49 MB of identical page bytes. libarchive shared one or two
leaf pages despite retaining 82% of rows. Exact repeated-session reuse
of one snapshot is a different mechanism and not limited by transfer
between releases. This overlap measures a ceiling, not elapsed time.
The existing *warm* catalog already shares page checks inside a scan;
keep independent opens independent. Hold a new generic cross-snapshot
decoder cache; only a cold multi-snapshot run with measured near-total
path/content stability warrants testing.

See [source comparison](SOURCES.md) and [six exact receipts](raw/measurements.txt).
