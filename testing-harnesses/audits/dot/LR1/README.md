# LR1: FastCDC's paired recurrence against ZeroS3's four-step loop

**Verdict: PROMISING; not an integration recommendation yet.** Tested the paper's shifted-Gear approach against the real incumbent, not a per-byte scalar timing baseline. Retained the exact alternative and the negative control. No format changes.

- Pin: DF31 close `48f26a3`; Go 1.27.0, x86-64 cloud guest. Literature and algebra: [SOURCES.md](SOURCES.md).
- Six rotated screen rounds: initial paired version cut median local chunker time by about 21% random, 30% source text, and 41% zeros. The grouped zero-test control was slower on all three chunker medians (about 31%, 8%, and 6%); native repeat ingest was mixed. Do not advance the grouped variant.
- Eight alternating confirmation rounds: final paired patch includes exact full-word high-mask fallback. The native repeat-ingest lane uses a prewarmed store and one CPU to avoid conflating the scanner with pipeline scaling.

| 8 MiB lane | Incumbent median | Final patch median | Median matched patch/base ratio |
|---|---:|---:|---:|
| Chunker, uniform pseudo-random | 9.16 ms | 7.61 ms | **0.787** |
| Chunker, repeated real source | 9.30 ms | 8.65 ms | 1.093 |
| Chunker, zeros | 9.42 ms | 7.51 ms | 1.040 |
| Repeat ingest, uniform pseudo-random | 31.10 ms | 30.55 ms | 0.940 |
| Repeat ingest, repeated real source | 29.76 ms | 31.44 ms | 0.972 |

The range was wide and the median of the per-pair ratios does not always agree with the ratio of independent medians. Only the random chunker lane gives a clear directional signal in both designs; do not claim a clean source/zeros confirmation or a whole-ingest win. Allocation counts were unchanged; the additional shifted Gear table costs 2 KiB and nothing on disk.

- Qualification: full-word differential against the scalar oracle (including 3,200 randomized scan windows and high masks in the final variant), min/target/max and EOF edges, native CDC/golden and sync parity tests, standalone build/vet, and patch reconstruction all passed.
- Keep the final paired patch for independent reproduction on a stable host. Measure clean, same-host CDC and **signed mixed PUT** workloads before an integration decision; preserve every CDC v1 boundary and existing storage. Full suite and real-device/cloud tests not run.
- Evidence: [reproduce](REPRODUCE.md), [screen](raw/screen-summary.tsv), [confirmation](raw/confirm-summary.tsv), [qualification](raw/qualification.txt).
- One diagnostic CPU profile per source-repeat lane found the incumbent scanner at 26% cumulative CPU and the candidate at 23%. These are exposure measurements, not a matched CPU/op finding. See [profile summaries](raw/profile-top.txt).
