## DF132 raw compressed-member repeat screen (new research direction, not accepted)

Current DF135 chooses an owned reference per pack by fitting repeated content-defined segments once the maintenance batch is admitted. Its initial quarter-of-records screen needs considerably more I/O than the 128 KiB DEFLATE-based raw pack estimator. Consequently, compressed members (wheels, jars, gems) can be rejected despite exact byte repeats that would repay the reference; DF132's own markup-safe wheel lab is the relevant open lead. Do not duplicate planned DF137's grammar over references or DF128's ingest fingerprint persistence.

Primary research review: [Policroniades & Pratt, USENIX ATC 2004](https://www.usenix.org/legacy/publications/library/proceedings/usenix04/tech/general/full_papers/policroniades/policroniades_html/rabinPaper.html) shows that already-compressed collections have sharply differentiated inter-file redundancy by archive structure, and unpacking/recompression was usually not worth the additional savings except independent-member formats. [Yan et al., HotStorage 2016](https://www.usenix.org/system/files/conference/hotstorage16/hotstorage16_yan.pdf) compares source-release archives compressed with different tools/versions: much semantically identical data has little bytewise redundancy. Its CRC32/length metadata matching is a useful *candidate hint* only; ZeroS3 must retain exact compressed-stream identity and current verified decoding, not trust archive checksums or substitute content equivalence. [Zhang et al., IEEE TC 2024](https://ranger.uta.edu/~jiang/publication/Journals/2024/IEEE-TC%28Delta%20Compression%20Yucheng%20Zhang%29.pdf) identifies recurring chunks around metadata-changed packed records and exploits existing container reads for base candidates, suggesting piggybacking on already-paid raw samples or actual verified locality instead of a second full pack pass. [Li et al., Electronics 2026](https://doi.org/10.3390/electronics15204712) reports cross-backup historical candidate preference; use as a control for related-version cohorts, not proof of equivalent benefits in this store. [Hoobin et al., PVLDB 2011](https://www.vldb.org/pvldb/vol5/p265_christopherhoobin_vldb2012.pdf) motivates representative small shared dictionaries but does not solve detecting which compressed record families repay them.

Prospective experiment, no implementation/default: separate prefilter from acceptance. Match exact native refSegments fingerprints only among different sampled records; compare independent random slice positions, correlated normalized-offset windows in related size/version cohorts, and complete-record sampling at the same strict byte budget. An observer using parsed existing member boundaries can be another control, but hints must be validated against actual encoded payload ranges. Measure precision/recall against actual native choosePackReference, storage gain after real physical packing, additional read bytes, first/warm ranges and rewrite cost. Corpus: contemporary Python wheels/JAR/gems with known repeated compressed members, independent random media/PNG, tar.gz across tool versions, mixed packs and version-interleaved histories. Distinguish semantic duplicates that require reversible canonical encoding from byte-identical compressed members; no assumption of both. Freeze heldout before tuning. Study a second repeat-only admission lane only if the estimated gain pays pack pages and rewrite costs and false-positive work on media is bounded.

## First exact native screen, December 22

Exact corpus: MarkupSafe 3.0.3/3.0.4, 69 manylinux raw wheels (1,637,233 bytes) from the earlier DF132 dev set; predeclared held-out charset-normalizer 3.5.2/3.5.3, 12 manylinux x86_64 raw wheels (3,126,635 bytes). Downloads used public package metadata with SHA-256 verification; package files are never executed or included in this repository. Both sets are unique by actual content hash. Raw manifests identify exact versions and content digests.

Native refSegments on full records and exact byte equality, with a stricter 128KiB read budget per draw-set than all stock caller limits. For large records compare original seeded sample offset with an aligned normalized offset shared across selected records; clipped edge segments are excluded. No new format, no checksum trust, and no native policy modification. 128 deterministic seeds per cohort.

| Cohort | Exact cross-record repeated bytes, full | Native reference selected | Independent vs reference coded record/page bytes | Seeds with ≥5% repeated sampled bytes (random→aligned) |
|---|---:|---|---:|---:|
| 69 dev wheels | 431,971 | yes | 1,609,123 → 1,142,036 | 128 → 128 |
| 12 held-out wheels | 609,276 | yes | 3,127,787 → 2,510,484 | 14 → 128 |
| Dev grouped synthetic | 231,651 | yes | 1,351,629 → 1,140,047 | 113 → 128 |
| Held-out grouped synthetic | 123,258 | yes | 3,127,019 → 2,516,636 | 14 → 128 |
| Dev mixed with random records | 195,529 | yes | 1,627,067 → 1,420,714 | 114 → 114 |
| Two size-matched random controls | 0 | no | unchanged | 0 → 0 each |

The current exact chooser sees reference opportunities in both real cohorts. The aligned draw detects the held-out opportunity in all 128 seeds versus 14 in the ordinary random slice control at the same 131,072-byte sampling budget. The dev wheels are small enough that aligned and ordinary use the same full records; do not attribute their gain to alignment. The grouped controls concatenate three input members in memory and are not claims about native CDC record geometry.

Observed repeat fraction is a useful detection signal, not an unbiased estimate of global savings; aligned windows intentionally concentrate on similar relative regions. In particular, the heldout exact reference gain (~19.7% relative to the native independent coded bytes) is below the default 25% raw-packing benefit threshold. A second repeat-only actual admission would need bounded work and exact estimated physical gain; the sample must not itself authorize a store rewrite. A real staged-pack control follows separately.

## Native CDC and staged-pack validation

The first direct stage control used whole wheel bytes. Dev wheels were legal raw records, and native stage materialized the reference with verified logical records, but larger held-out wheels exceeded the native 256KiB chunk limit and were rejected. This negative lab attempt is preserved; the larger whole-wheel selector experiment cannot by itself model actual engine pack routing.

A corrected control uses native findCDCBoundary, exact CAS deduplication, real staged raw and compressed packs in local temporary stores, and native verifyPackFile against every expected logical digest. It stages the same verified record set with the current independent coder and with its usual reference selection; the raw pack is published only in the temporary store for the existing native raw-sampler estimate. The new reference packs remain staged and are verified and removed, not introduced into normal online maintenance.

Two additional confirmation cohorts fixed before fetching/testing after the first pilot: orjson 3.12.0/3.13.0, 12 raw manylinux x86_64 wheels (1,570,243 bytes); Inter WOFF2 fonts 5.2.8/5.3.0, 252 extracted files (3,577,112 input bytes, exact CDC dedup leaves 134 records / 1,788,556 unique logical bytes). All public source hashes are in manifests. Size-matched random control created independently with deterministic PCG. All six native CDC stage cases passed exact full-pack verification and expected logical-record checks.

| Cohort | Unique CDC records | Repeat signal ≥5%, random/128 → aligned/128 | Existing raw estimate | Raw allocated bytes | Ordinary coded allocated bytes | Native reference allocated bytes | Raw logical gain |
|---|---:|---:|---:|---:|---:|---:|---:|
| MarkupSafe dev | 72 | 128 → 128 | 1.07% | 1,642,496 | 1,601,536 | 1,142,784 | 30.57% |
| charset-normalizer held | 44 | 14 → 27 | 0% | 3,133,440 | 3,125,248 | 2,514,944 | 19.72% |
| Random control | 49 | 0 → 0 | 0% | 3,133,440 | 3,133,440 | 3,133,440 | 0% |
| Mixed dev/random | 73 | 100 → 100 | 1.11% | 1,642,496 | 1,626,112 | 1,421,312 | 13.61% |
| orjson confirmation | 28 | 0 → 0 | 0% | 1,572,864 | 1,572,864 | 1,224,704 | 22.13% |
| Real WOFF2 control | 134 | 0 → 0 | 0% | 1,798,144 | 1,798,144 | 1,798,144 | 0% |

The meaningful positive is the dev cohort's 30.57% real native pack logical saving: the current raw-screen estimate was only 1.07%, so it declines a batch whose actual current native reference representation clears the 25% selection threshold. The other real native reference gains are useful (19.72%, 22.13%) but below that default threshold. The mixed control has a positive repeat hint despite only 13.61% realized gain. Consequently a heuristic based on the repeat fraction alone is not an adequate admission rule.

The large whole-wheel pilot's aligned-window result does not transfer directly to actual CDC: heldout native records only improve from 14 to 27 of 128 seeds at 5% observed repeat. Orjson alignment improves detection at 0.5% (24/128→125/128) but neither reaches 5%. This is exactly why the initial whole-record pilot is not considered native qualification. The real font and random controls produce zero repeated-segment signals and no reference.

Potential next pass: use repeat evidence only to nominate a bounded read-only native reference-cost preview for raw packs already declined by stock; prove that the current reference encoder's assessed physical saving clears the existing policy. maintScreenRaw is before retire.add; do not implement a speculative retirement or use a sample to authorize deletion. Account all extra reads against the same raw-pass budget, preserve source selection/foreground caps, and compare with actually selected production maintenance batches. The current tests establish staged-pack feasibility on one above-threshold family, not a general online policy. Keep the direction unresolved until multiple independent positive controls and real cost/false-positive evidence support it.

Reproduce the corrected stage lab by copying code/zeros3_backlog_reference_native_cdc_test.go beside the exact rolling30 engine and compiling go test -c -o stage.test zeros3.go zeros3_backlog_reference_native_cdc_test.go. Set ZEROS3_REFERENCE51_DEV, ZEROS3_REFERENCE51_HOLD, ZEROS3_REFERENCE51_CONFIRM and ZEROS3_REFERENCE51_FONTS to the extracted, manifest-verified data roots and run ./stage.test -test.v -test.run '^TestBacklogReferenceStage51$'. Compile only this test file, not the earlier pilot copies with the same helpers.

## Order robustness and threshold separability

Repeat the entire corrected native stage with arrival order and independently digest-sorted CDC records. Both six-cohort runs passed; the genuine reference gain is stable while the small-screen detection distribution is not. Aligned 128KiB sampled repeat median (arrival→digest order), and reference logical raw saving:

| Cohort | Repeat median | Actual native reference gain (raw logical file) |
|---|---:|---:|
| Dev | 12.56% → 17.56% | 30.57% → 30.26% |
| Held | 0% → 0% | 19.72% → 19.71% |
| Mixed | 5.75% → 5.36% | 13.61% → 13.52% |
| Confirmation | 1.25% → 0.69% | 22.13% → 22.12% |
| Random, compressed fonts | 0% → 0% | 0% → 0% |

The dev 10th/90th percentile of sampled repeat is 7.33%/18.03% in arrival order and 12.23%/22.25% in digest order, while mixed 4.48%/11.31% and 0%/10.18%. The overlap rules out a defensible direct admission threshold from this sample alone. A low-threshold repeat hint followed by the existing reference encoder's actual cost preview remains promising, as long as preview work is explicitly bounded and cached by exact immutable pack identity. The raw deflate lane must remain unaffected and should retain priority over an optional preview. The additional order runs are best evidence for a targeted experiment, not for lowering the default 25% requirement.
