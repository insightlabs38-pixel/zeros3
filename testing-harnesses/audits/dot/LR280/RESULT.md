# LR280: compact CPU model fails a repeatable holdout
**Do not select either rule.** The geometry model and threshold policy were frozen using LR279 timing only. Held-out HAR561 plain, Gisette256 Snappy dictionary, and Go source Arrow were evaluated on both CPU IDs. All **92,160** independent ranges compared exactly. Calibration identities match LR279. [Complete policy table](HOLDOUT.tsv).

| Policy | Median regret | p90 regret | Maximum regret |
| --- | ---: | ---: | ---: |
| Geometry model | 1.000 | 1.187 | 4.382 |
| Simple 128 KiB cover then union | 1.050 | 6.339 | 8.174 |

Regret is example-by-example CPU divided by the best actual admissible arm on that pin. Geometry median CPU was 0.107× windows, p90 0.976×, max 1.050×. Median allocated bytes were 0.118×, p90 0.954×, maximum 1.000× windows. These are an internal warm batch, not endpoint scheduling or physical I/O. The good aggregate masks a repeatable >1.50 defect on **spread Go Arrow 16 and 32**; at 32, cover was ~4.36–4.38× faster than the chosen union despite spanning ~0.5MB.

The feature-nonnegative fit assigned zero to expanded uncompressed bytes. On Go Arrow n=16, union expands 1,383,848 plain bytes across 16 segment visits; cover visits seven segments and expands 509,680 plain bytes although its logical delivery span is larger. A logical-byte penalty alone prices that trade backwards. This is a diagnosed correlation, not new validation. Next test type-dependent reconstruction work and repeated-block visits against new physical configurations. Do not silently tune and rescore this holdout. Published earlier batching opportunities stand; no new engine policy, auth behavior, or format.
