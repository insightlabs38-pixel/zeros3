# LR63: CLR release history after semantic normalization

**PROMISING for cold archives; rejected for ordinary reads.** Full releases from two NuGet families and three controls; retained no engine changes.

| Actual ZeroS3 v3 envelope and replay | Raw basis → raw target | Managed packed basis → managed packed target |
|---|---:|---:|
| Newtonsoft.Json 13.0.3 → 13.0.4 (64 KiB configured frame span) | 147,967 B; 3.16 ms | 40,491 B; 72.13 ms |
| Immutable 10.0.3 → 10.0.4 (64 KiB configured frame span) | 4,026 B; 0.405 ms | 3,417 B; 36.18 ms |
| Immutable 9.0.4 → 10.0.4 (64 KiB configured frame span) | 71,323 B; 1.43 ms | 22,708 B; 34.48 ms |

Timing is seven repetitions, in-process, CPU-pinned, warm pre-existing basis bytes, including native packed inverse and exact original receipt. Native envelope frame spans are a target, not a hard read cap: this Newtonsoft run measured a largest span of 140,642 B raw and 77,917 B packed. CLR inverse still performs whole-object work. Its standalone median on the target was 79.67 ms and 33.27 ms on the two held-outs; optimizing the patch codec alone cannot meet the 1.25× replay gate.

- Eight external format/codec lanes × five pairs × two levels: 80 exact artifacts. Level-9 separated lanes beat packed by 8.0% on held-out Newtonsoft, lost by 1.8% on held-out Immutable. XOR won isolated lanes but made no difference to either held-out's best byte count. Cold both-object cost for vertical external was 293,702 vs 419,737 B on Newtonsoft and 106,771 vs 106,765 B on Immutable. Costs if the normalized basis **must be added beside existing raw** are worse than this replacement calculation.
- Same-budget native raw method-identity anchors were exact but did not help: they diverted some literal ranges into exact copies while increasing Newtonsoft's 64 KiB v3 result from 147,967 to 149,635 B. Forty raw native envelope cells, seven exact native component round trips.
- Stock managed group pricing incl. group-ID nodes and recipe material, excluding pack record tax and allocation: in the two holdouts 268,955/15,177 B. A bounded previous-group ±1 similarity probe lowered this to 131,085/7,053 B, still above the whole packed v3 experimental control. No claim that any of these are actual on-disk store allocation.
- Five full PDFs exported in the cloud browser; Cross-Backup First read as publisher HTML. See PAPERS.md. Adjacent basis was best of tested older/adjacent/unrelated choices; no broad backup policy change inferred.
