# LR174: Multipart alignment and CDC resynchronization

**Useful client-side design bound; no default change.** Seven 14 MiB fixtures
(zeros, deterministic random, three patterned families, and held-out Go files
and binaries), 77 legal split positions, two placement policies. All results
use the existing CDC v1 implementation and native stream checks.

| Fixture | +1599: logical bytes without an exact source span | Distinct output chunk bytes not present in any source part |
|---|---:|---:|
| Zeros | 9,437,184 | 0 |
| Random | 41,712 | 41,712 |
| Repeated line | 9,437,184 | 2,883,584 |
| Repeated line with random islands | 4,181,487 | 3,657,199 |
| 127-byte motif | 9,437,184 | 9,437,184 |
| Go source sequence | 75,168 | 75,168 |
| Toolchain executables | 74,914 | 74,914 |

On fixed splits, none of the 21 nonzero shifts across zeros, the repeated line,
or the 127-byte motif rejoined before EOF. Random and the two toolchain fixtures
rejoined every time, but max uncovered spans were 102–337 KB. Looking ahead to
the next canonical boundary recovered all spans in all 77 cases; the largest
first-part size change was 262,143 bytes. The physical-byte column counts
unique raw digests absent from the uploaded parts, **not** bytes necessarily
written after considering earlier CAS content, compression, or pack overhead.

- [Gregoriadis et al., 2026](https://arxiv.org/pdf/2610.13704) isolate the base
  cut rule versus size bounds, normalization and caching; their low-entropy
  comparison and calibration argue for the patterned holdouts here.
- [Udayashankar and Al-Kiswany, 2025](https://arxiv.org/pdf/2505.21194) analyze
  forced maximum cuts and shifts separately from base sequence anchors. Their
  SIMD throughput is not a proxy for a multipart resynchronization guarantee.
- [Xia et al., ATC 2016](https://www.usenix.org/system/files/conference/atc16/atc16-paper-xia.pdf)
  is the Gear/min/normalization baseline. [Hugging Face Xet chunking](https://huggingface.co/docs/xet/main/chunking)
  describes production Gear-based local-shift behavior; the forced-cut lane
  shows where a locality assumption needs explicit qualification.

Do not make the server trust a part-boundary hint or change CDC v1. A
format-aware client with local source access can move boundaries while
preserving S3 limits. That costs a scan and may reduce concurrency or change
the multipart ETag; native end-to-end upload CPU, physical storage across
versions, and multi-megabyte larger windows should precede a client change.
