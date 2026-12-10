# MA1019: target-filter gain survives complete authority-candidate preparation

Twenty-four native preparations on jq and curl gzip release pairs, four paired rounds plus stock A/A. This scope includes input/manifest checks, materializing the source closure, compiling the patch, constructing the representation, and profiling all staged frame dependencies. Every root, record byte, ordered per-frame dependency ID and modeled replay-score value matched stock. This is not a timing of the complete planner's base search or service ingest.

| Real pair | Stock → gated candidate CPU median | Paired CPU ratio | Stock → gated allocation |
| --- | ---: | ---: | ---: |
| jq | 486 → 97 ms | 0.208× | 80.49 → 13.52 MB |
| curl | 2.055 s → 0.276 s | 0.130× | 165.60 → 31.13 MB |

A/A CPU paired ratios were 0.943× and 1.018×. Native lookup-key counts and outputs match MA1014 at the broader profile boundary. `profile_us` in the receipt is the existing modeled replay estimate, **not** measured CPU. The first harness build used ordinary equality on a slice and was corrected to exact ordered comparison before any native timing. The clean portable patch is [MA1018](../MA1018/RESULT.md).
