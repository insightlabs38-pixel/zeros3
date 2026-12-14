# MA3253: Writer wait is attributed to LIST's long snapshot lock

Repeat the exact MA3249 signed 15 ms/32-row workload, with stock
partition, inside-lock reserve, and duplicate stock. Two rotated
profile rounds. All 480 timed LIST bodies and 864 real signed
Create/Abort pairs were exact. Mutex samples are attributed to the
unlocking stack, not measured per-call lock hold duration.

| Round | Stock / inside reserve / duplicate | LIST share of mutex delay |
| --- | ---: | ---: |
| 0 | 485.50 / 251.93 / 567.13 ms | 99.5–99.9% |
| 1 | 656.87 / 575.54 / 504.65 ms | 99.6–99.8% |

Values are accumulated waiter delay attributable to
`Store.ListMultipartUploads`, not response latency. The inside
reserve reduced the attributed delay versus both controls in
round 0, and fell between them in round 1. The block profiles also
contain intentional HTTP/goroutine waits and are not a writer-only
latency counter. No data rules out scheduler/GC effects in the
separate uninstrumented tail traces.

Focus on shortening or moving work out of the global snapshot
critical section. Do not promote the inside-lock reserve on
these profiles. Reproduce with `bash ma3253/run.sh`; the raw
profiles and per-arm exact request receipts are retained.
