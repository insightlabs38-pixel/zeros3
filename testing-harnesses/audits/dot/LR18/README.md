# LR18: preserve exact manifest proof, skip unnecessary row materialization

**EFFECTIVE on large native bundles.** Six full browser PDFs, current Go guidance and a publicly indexed November 2026 CPU stream study informed the experiments. Keep the original whole-manifest SHA and native schema checks. The guarded prototype proves the canonical non-chunk JSON bytes by typed re-encoding before using exact raw digest/length rows; unfamiliar representations use the old parser. Binary projection retains the original native chunk-list identity check and all other parsing checks.

| Five-pair full verification | Time | Allocated B/op | Exactness |
|---|---:|---:|---|
| 120 MB, 204,307 occurrences, original JSON | −23.2% (5/5 pairs faster) | 84.9→43.2 MB (−49.1%); allocation calls −99.1% | Entire wire SHA and complete verified stats unchanged |
| Native JSON clone store, 90,643 occurrences | −30.3% (5/5) | 33.3→17.7 MB (−46.9%) | Same emitted wire and stats for this representation |
| Native binary clone store, same payload inventory | −14.6% (3/5) | 37.2→17.3 MB (−53.5%) | Same emitted wire and stats for this representation |
| Small native catalog | Timing mixed | Effectively unchanged | Size gate avoids the new parsing path |

All times are paired medians against the **selected MA28 reader**, not stock DF33. Go 1.27's v1 API already uses the v2 backend; calling v2 with v1 compatibility options left allocation essentially unchanged. An ungated canonical experiment actually added overhead on tiny manifests. The evidence favors typed projection, not a blanket parser replacement.

**Representation is separate from decoding.** The existing binary option reduced raw manifest bytes from 8.60 to 3.34 MB and allocated local store space from 59.27 to 53.99 MB (−8.9%). Both controlled stores contained the same 563 unique payload chunks and 48 MiB of verified payload. This experiment did not introduce the option or convert anyone's data. Shared gzip narrowed the raw gap substantially: on the wide corpus, 19.29 versus 7.48 MB raw became 8.25 versus 7.44 MB; on the small catalog JSON actually won under shared gzip (23.6 vs 33.4 KB).

The saved code is a qualified research prototype, not a default change. If integrating later, factor the shared canonical scan and binary row boundaries so the verified paths cannot drift. No change to accepted formats, default toolchain, or stock import authority. See [source notes](SOURCES.md), [reproduction](REPRODUCE.md), [measurements](raw/full-paired.tsv) and [the patch against MA28](patches/projection-after-ma28.patch).

Qualification: six focused and three race-enabled top-level tests passed on the exact MA28-relative patch, including verified full/delta import paths and four fixed wire receipts. The single-file build passed. The standalone DF33 patch reproduced all four receipts separately, and ordinary pretty-printed JSON used the exact fallback. No full suite was run.
