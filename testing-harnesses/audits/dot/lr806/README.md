# LR806: lossless metadata compression on actual raw packs

[Git pack indexes](https://git-scm.com/docs/pack-format) separate smaller
common offsets from overflow offsets. [RocksDB format v4](https://rocksdb.org/blog/2019/03/08/format-version-4.html)
derives contiguous index handles between restart points. Its [2026
interpolation work](https://rocksdb.org/blog/2026/05/04/interpolation-search.html)
also illustrates that cheaper space and faster lookup are independent.
ZeroS3 already uses contiguous record payloads; full chunk hashes still
have to survive every candidate.

Read 34 native V2 files without modifying them. Validate the body digest,
index/footer CRCs and every record header first. All 395,073 canonical
index rows round-tripped byte for byte through fixed compact rows and a
32-row anchored layout. Also price 32-row DEFLATE frames (directory,
check and raw-fallback flag charged) and a nonrandom-access whole index.

| Actual native cohort | Full pack bytes | 43-byte fixed | Anchored | Framed DEFLATE | Whole-index control |
|---|---:|---:|---:|---:|---:|
| Archive-derived 64-byte chunks | 17,304,064 | −6.82% | −9.66% | −10.78% | −12.72% |
| MA2498 small-object native fixture | 55,824,299 | −4.26% | −6.03% | −6.18% | −7.54% |

Percentages are byte accounting against complete native files, not new
files written or ext4 allocations. All files were raw V2. For ordinary
uncoded CDC records at 16 KiB or larger, even saving ~13 bytes per row is
under 0.1% before other overhead. Do not generalize the tiny-record
result or replace the current format. A real format change would
change pack IDs and need feature fencing, remote/stub and decoder
coverage, range economics, and physical allocation after repack.
[MA2835](../ma2835/PLAN.md) first prices exact cached ordinal/scan cost.

Reproduce the tiny cohort with MA2815's hash-checked MA2777 fixture;
the other two files come from the native MA2498 fixture. JSON records
every input's complete SHA-256, version, row count and pricing. The script
takes the cohort label followed by read-only pack paths.

A [fixed-seed page-window model](window-results.json) preserves the
actual file's index starting alignment and compares uniform and
clustered ordinals. At 4 KiB / eight cached pages, on the uniform
trace fixed rows changed misses by about −5.0% (archive-tiny) and
−0.3% (small-object). Anchors instead increased them by about 9.1%
and 14.9%, because the prefix and selected tuple can cross pages.
Clustered access improved for both encodings. These are modeled
metadata windows, not observed HTTP requests. [MA2835](../ma2835/README.md)
separately measured cached CPU and found a large anchored point penalty.

Native follow-up: [MA2836](../ma2836/README.md) found a better direct
layout for all-raw rows, while [MA2837](../ma2837/README.md) confirmed
5.7–9.0% fewer allocated blocks in synced lab files but slower direct
file probes. No on-disk ZeroS3 format change is selected.

[MA2838](../ma2838/README.md) controlled window locality on both native
cohorts. Fewer warm metadata calls did not make raw40 faster in the
clustered direct-file workload. The production locator remains an
independent consumer to test; no format has been adopted.

[MA2840](../ma2840/README.md) then used the actual direct-to-locator
scanner shape and verified every record against the native disk worker.
Its memory-buffer scan improved 19–29%, while actual locator building
attenuated the benefit. [MA2841](../ma2841/PLAN.md) tests file transfer.

[MA2841](../ma2841/README.md) confirmed cheaper warm scanning but not
cheaper full locator formation. [MA2842](../ma2842/README.md) additionally
removed a duplicated raw header field in a lab file, reaching
7.6–12.0% fewer physically allocated bytes while retaining the digest
anchor and exact payloads. No production format is selected.
