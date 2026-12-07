# LR167: validated, snapshot-local lookup hints

**PROMISING on recurrent keys, not selected.** Test whether a small, cohort-local table can skip repeated exact locator lookups beyond MA281's bounded eight-way windows without bringing back the heap map that hurt mostly distinct cohorts. Fixed direct-mapped 16/32-slot tables and a 16-slot policy that disables itself after 32 requests with fewer than two hits preserve output position and exact SHA-256 key equality. All misses (including slot collisions) fall back to native lookup; nil is reused only on the exact same immutable snapshot.

| 254-key windows, median same-round elapsed ratio vs native | 16 fixed | 32 fixed | Early gate | Native A/A |
|---|---:|---:|---:|---:|
| Distinct hits, discovery / second corpus | 1.069/1.047 | 1.113/1.045 | 1.046/1.018 | 1.059/.982 |
| Distinct misses | 1.407/1.274 | 1.602/1.236 | 1.119/1.035 | .990/1.028 |
| Eight repeated known keys | .349/.382 | .360/.382 | .356/.382 | .991/1.093 |
| Repeats beginning after the first 32 records | .541/.690 | .485/.693 | 1.009/1.021 | 1.003/1.012 |
| Interspersed repeated hits and misses from start | .484/.625 | .403/.596 | .503/.623 | .976/1.006 |
| Six repeated absent keys | .682/.222 | .388/.195 | .638/.195 | 1.007/.987 |

Two local fixtures use different digest families; the second rotates three segments into sealed packs and checks a retired-pack snapshot as a separate exactness test. Samples cover six widths, seven locality regimes and six rotated timing rounds per corpus, always with scalar native results as the oracle. Good performance at high recurrence does not prove sufficient prevalence on the write path; MA282 only measured group widths. Heavy no-hit regressions and late locality missed by the gate rule out a default. The useful next step requires a workload where repeated keys (not just large groups) are known cheaply, or recording that traffic distinction without adding a second full lookup.

No change to durable format, SHA proof, retry order, or runtime code. [Research sources](SOURCES.md) · [Reproduction](REPRODUCE.md).
