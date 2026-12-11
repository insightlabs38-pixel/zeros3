# MA1517: length strata under the existing payload budget

Reuse the 48 exact native-compressor trial packs and 16 seeds from MA1513. From verified index lengths, group records by length (≤16 KiB, ≤64 KiB, or wider). Choose byte-weighted samples within each stratum, without increasing the incumbent's planned payload bytes. If there aren't two useful groups or the initial choices don't fit, use the reference plan. Estimate each stratum separately, combining by its live-byte share. No new data reads were performed by this shadow and no production selection changed.

| Strategy | False accepts / rejects | Modeled probe bytes | Modeled needless rewrite |
|---|---:|---:|---:|
| Stock byte strata | 73 / 110 | 124.42 MB | 213.12 MB |
| One per length group | 104 / 148 | 74.65 MB | 171.03 MB |
| Fill within the same per-case cap | 74 / 105 | 119.78 MB | 157.20 MB |

The fill mode fits on 552/768 scenarios and models less needless input rewriting, but classification tradeoffs change sign by family. Its mean absolute error was slightly worse than stock; pruning probes based on known costs can itself bias which records are sampled. The exact incumbent planned-byte cap can be calculated from lengths before encoding, but this experiment does not quantify that planning cost. Reused near-boundary data is not a held-out pack distribution, and weighted bytes are not executed rewrites.

Keep as a research candidate, not a rollout. A useful confirm set would use real index length distributions/existing object position, real pack rewrite sizes, and a fixed total pass cap. Add the MA1513 helper and use the same source fixtures to reproduce.
