# MA1382: length-weighted adaptation for escaped LIST keys

Follow-up to MA1380. Supplement the cheap eight-key escape-density sample with a length-weighted tail check. The check uses aggregate long-key contribution and inspects the longest key only when that tail is material. Compare incumbent, always-exact URL sizing, sample only, and sample plus tail. Eight shapes, all 5,376 warm direct-handler response digests exact.

| Lane | Incumbent allocated | Sample only | Sample + tail | Paired median wall, incumbent → both |
|---|---:|---:|---:|---:|
| Unicode-heavy URL | 2.82 MB | 1.04 MB | 1.04 MB | 2.50→1.87 ms; 7/7 |
| Isolated long URL-escaped keys | 683 KB | 683 KB | 413 KB | 0.92→0.73 ms; 6/7 |
| Skewed escaped holdout | 709 KB | 709 KB | 447 KB | 0.98→0.85 ms; 7/7 |

The tail check stayed off on long ASCII, skewed URL-safe names, one isolated heavily escaped name and ordinary short paths. Short URL paths' allocation stayed the same and median wall was 0.454→0.471 ms; phase and signed controls are needed before deciding whether that cost is real. Native XML without URL encoding keeps the stock estimator. This is still a test-only sizing branch, not selected for the qualified patch bundle.
