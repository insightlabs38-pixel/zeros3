# LR30: pricing explicit Zstd restarts using stored record touches

**Verdict: PROMISING, not a policy promotion.** Mixed explicit/modeled units now have a working exact scratch-store prototype. The richer selectors are workload-dependent; no evidence supports making one a new default. [Sources](SOURCES.md) · [Method](DESIGN.md) · [Reproduce](REPRODUCE.md).

**Question.** MA41 showed that fewer logical plaintext bytes can reduce native CAS reads, but block-crossing behaves differently. Using four primary papers from 2026, test whether actual record-touch calibration ranks sparse exact restart decisions better than LR29's plaintext-reach proxy, at the same physically allocated construction footprint.

| Comparison | Measured result |
|---|---|
| Working mixed construction | Three native stores reproduced all original compressed bytes and 206 exact ranges, including nginx (all-explicit still refused). Existing unit formats and default constructor remain unchanged. |
| Ordinary reach selector, nginx | 4.05% / 7.54% fewer stored record bytes on 226 held geometry requests, at +20,480 / +45,056 bytes actually allocated for construction. Full explicit projection remains refused. |
| Full physical endpoint calibration | Lua ties. At matched +16,384 bytes, Lua-next improves from 7.97% to 12.70% fewer held records. Zstd source sees only +0.43 points at the lower budget and favors reach at the higher budget. |
| One-third sample ("pilot") | Not consistently better; on Lua at 12% nominal unit budget it cost +16,384 vs +8,192 real bytes and saved less I/O. Nominal unit budget did not ensure equal real allocation. |
| Joint cross-block selection | Five of six matched cells tie overall. At +20,480 actual bytes, Zstd source improves from 14.21% to 15.99% fewer held records but targeted crossing totals are unchanged. |
| Sparse physical pilot for nginx | At +20,480/45,056 allocated bytes, the sparse trial yields 6.99%/11.82% fewer held records versus 4.05%/7.54% for reach. Upper-budget crossing totals fall 6.97% versus 1.32%. Trial root itself costs +110,592 allocated bytes. |

**Evidence:** 3,585 exact policy reads and 27 whole reconstruction receipts in the initial matrix; another 2,532 exact reads and 18 whole reconstruction receipts in the joint experiment. Counts include calibration; performance comparisons exclude calibration and disclose the held geometry mix. Sparse control adds 2,034 exact requests and six whole originals (8,151 and 51 across all three matrices).

**Encoding overhead.** A fixed 1-in-7 substitution adds 0.9–1.4% parser B/op in three ordered pairs across Lua, nginx and Zstd source. Elapsed timings are inconsistent; this does not price the extra scratch pilot build.

**Limits:** Pack counters are actual request-local record fetches including record headers, not block-device traffic. Allocation is fresh ext4 construction footprint before pruning the original, not long-term storage. Capture of whole/selective wire uses existing integrity checks. No claim of production p95, remote behavior, or generality beyond the tested geometry. The prototype passed the targeted Go race run with three real mixed stores and 206 exact ranges, the existing reach-feature guard, standalone build, and an exact patch reapplication. No signed production or authority-retirement verification was run for this research patch.

**Recommendation:** Retain the selective constructor patch as research. Use the cheap reach baseline and compare real allocation plus aligned/crossing read effects on any candidate object before adopting. Do not pay an extra calibration build or add complex joint selection without an observed workload-level win.
