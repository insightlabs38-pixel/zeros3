# MA1253: sweep manifest density without changing the sparse gate

The same large objects and a growing ordinary small-object roster were reopened across six real persisted-locator profiles. Full and projected pack sets and complete dry reports matched across 480 repeated plans. The first two profiles fall within MA1248's guard; all later profiles fall back on that port.

| Manifests / chunk digests | Runs | MA1248 gate | Point/full paired CPU | Point/full paired alloc |
|---|---:|---|---:|---:|
| 18 / 595 | 6 | sparse | 0.536× | 0.229× |
| 34 / 611 | 6 | sparse | 0.620× | 0.246× |
| 58 / 635 | 6 | fallback | 0.599× | 0.263× |
| 106 / 683 | 7 | fallback | 0.570× | 0.271× |
| 202 / 779 | 2 | fallback | 0.797× | 0.678× |
| 394 / 971 | 3 | fallback | 0.781× | 0.689× |

The conservative guard misses useful cases on this store. Do not raise it from one sweep: locator-run count moves too, and MA1240's denser larger fixture made point-side allocation worse. The fixture emitted old-local-path spill warnings during tier transitions (private temp path redacted in the receipt); every timed reopen still exhibited actual persisted runs and passed the exact baseline/point comparisons. This is a plan result, not another source or format change.
