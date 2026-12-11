# MA1690 | Distinct retained verdicts confirm private reachability scratch

Repeat MA1687 on DF77/78 with distinct payloads per object, bucket and retained version, plus a store whose normal repacker actually compresses the packed manifests. Independently retain all manifests in both research arms. Compare complete retained verdict values (owned digest/end arrays, identities and checks), materialized live chunk membership/lengths, manifest proofs and the exact subsequent GC report. All 84 independently signed live responses matched.

| Fixture | Process cumulative allocated bytes, separate → scratch | Median warm CPU |
|---|---:|---:|
| Dense, distinct current roots | 26,715,696 → 18,060,512 | 46.26 → 34.09 ms |
| Distinct retained historical roots | 9,261,000 → 7,592,608 | 14.34 → 13.35 ms |
| Recompressed store | 7,142,936 → 5,429,744 | 11.51 → 11.99 ms |

This independently confirms about 32%, 18%, and 24% lower allocated bytes. The compressed lane did not show a CPU gain; do not extrapolate speedups or device traffic. Exact retained verdicts prove the worker buffer can be reused without publishing borrowed bytes in these fixtures. The clean patch and concurrent/native race validation are separate in MA1693.
