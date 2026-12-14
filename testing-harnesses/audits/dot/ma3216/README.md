# MA3216: Exact flat roster overlay under membership churn

Uses actual DF95/96 Store types and the sealed native listing path as
the oracle. Tests use real curl/libarchive release paths and real
release membership differences with simulated request scheduling and
upload IDs. The bounded in-memory overlay holds at most 32 changes.
Capture is under Store.mu, sorting/merge outside it; a concurrent or
forced new revision does not install an older immutable vector.

1,800 ordered pages matched per normal and race lane; the forced
capture cut also preserved the old snapshot while refusing to cache it.
The 150-step churn runs rebuilt 6 vs 150 times per corpus.

Three-repeat method medians for 64 requests including roster setup:
| Churn trace | Sealed live | Eager exact | Bounded 32 |
| --- | ---: | ---: | ---: |
| curl | 75.7 ms / 6.63 MB | 122.3 ms / 3.41 MB | 4.15 ms / 0.36 MB |
| libarchive | 15.95 ms / 1.47 MB | 32.92 ms / 0.96 MB | 1.29 ms / 0.12 MB |

Stable curl eager/bounded 2.41/3.08 ms with identical allocation;
stable libarchive 0.70/0.65 ms, also same allocation. Don't infer a
stable-loop win over eager given timing spread. This experiment does
not wire or price real writes or break out writer lock tails. No
default proposal; MA3220 is a separate signed mutation/reopen proof.
