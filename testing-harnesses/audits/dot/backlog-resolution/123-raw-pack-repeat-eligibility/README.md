# DF137-I2: repeated segments in raw packs rejected by raw compression sampling
Unmodified exact DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Actual previous pinned public PyPI release wheels (charset-normalizer, multidict, xxhash) and WOFF2 holdout control; randomized same-size input control. Full source hashes and fetch scripts, not redistributed archives.

Split each actual object with DF139 native CDC, deduplicate exact hashes globally, stage and publish one raw pack per consecutive groups of four source objects within release directory. Thus actual sealed native packs/locators, all live digests explicit (controlled pack-level test, not a namespace lifecycle). Run native maintScreenRaw then maintMergeRepeats. The eligibility-only experimental arm marks raw usage entries as eligible for the one selection gate, without modifying source, raw payload pricing, physical usage, liveness or verification. Reuse existing native 32 MiB sketch budget and repeatGroup thresholds. Compare selected sets and forced-all physical upper bound via actual native stagePack, reference pages, and verifyPackFile. Native SHA validation and exact expected logical digest set pass on all actual packed arms.

| Cohort | Source raw pack bytes | Forced-all merged bytes | Actual gain | Sketch CPU |
|---|---:|---:|---:|---:|
| charset | 3,129,947 | 2,435,491 | 22.19% | 21.9 ms |
| multidict | 6,203,245 | 6,200,451 | 0.045% | 27.5 ms |
| xxhash | 4,022,591 | 4,017,908 | 0.116% | 19.2 ms |
| fonts | 1,800,228 | 1,797,748 | 0.138% | 20.8 ms |
| random | 3,130,151 | 3,129,911 | 0.008% | 34.0 ms |

All source packs rejected by original raw sampling; relaxed sketch eligibility selected zero packs on every family. The most promising genuine family, charset, has 36 relative records / 3 reference pages, but the actual forced-all gain of 22.2% remains below existing 25% ordinary rewrite economics and costs 1.16s CPU. Other families show negligible benefit. The sketch need not be universally applied. Source scope, existing rewrite limits and exact verification unchanged.

Resolution: do not enable raw sketches globally as an isolated gate change; consider actual heat/retention economics and compressed-member-aware fingerprints if additional benefit is demonstrated. First harness incorrectly attempted whole wheels beyond native chunk bounds; native verified producer correctly rejected them. Fixed by using actual CDC, with failed run retained. No production patch, no cumulative work.
