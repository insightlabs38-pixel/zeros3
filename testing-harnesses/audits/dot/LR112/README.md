# LR112: compress archive metadata without recompressing payload

**Metadata grouping is worthwhile on tree archives; no dictionary
required.** Use the exact emitted descriptor and manifest record
prefix, not a re-encoded surrogate. Original v2 and MA174 preview
v3 both verified before pricing. Every compressed group replayed to
its exact original bytes. Existing payload records were untouched.

| MA174 preview, P4 | Native | 32 KiB fast groups | Whole gzip |
|---|---:|---:|---:|
| cmark tree | ~90,590 B | 76,353 B | 75,955 B |
| LZ4 tree | ~197,180 B | 146,570 B | 146,545 B |
| jq tree | ~235,900 B | 167,467 B | 166,113 B |
| Litestream tree | ~2,160 B | 1,481 B | 1,278 B |

Per-group price includes nine framing bytes; no new global prefix
or terminator is priced in the table. On jq tree the existing metadata
was 116.9 KB. Standard 32 KiB groups priced 165,786 B total, 327 B
less than whole gzip, but fast groups spent only 0.77 ms encoding
versus gzip 2.90 ms. Fast group decode was 1.00 ms versus gzip
0.75 ms: lower encode time is not necessarily lower total on every
path. Four repetitions. Timings are in-memory codec overhead.

Per-record DEFLATE lost space and time relative to groups. A derived
dictionary usually made large trees larger after charging its digest,
so the small Litestream gain is insufficient reason to require base
metadata access. Tar/gzip lanes have little metadata to remove.
The transparent carry-forward candidate is a separate streaming
metadata transport for existing native bytes, not a new default
archive, and should be judged against stock gzip.
