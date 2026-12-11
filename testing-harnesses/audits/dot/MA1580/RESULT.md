# MA1580: single-page bridge with a simulated 20 ms GET delay

Repeat MA1578 with 20 ms added before every real loopback S3 GET,
keeping ZeroS3's normal adaptive sizing. Same releases and three
interleaved pairs, 1,200 signed responses exact. This is an RTT
sensitivity check, not a WAN congestion/throughput model.

| Frame size | Whole GETs | Whole remote bytes | Paired whole wall ratios |
|---|---:|---:|---|
| 64 KiB | 34 -> 31 | 2,555,904 -> 2,605,056 | 1.01 / .98 / .83 |
| 16 KiB | 36 -> 34 | 2,801,664 -> 2,834,432 | 1.03 / .94 / .92 |

Counts identical to loopback MA1578. Slowest baseline pair at
64 KiB has higher process CPU too; the wall gain is not all
request latency. Two improvement pairs at both widths, but one
slowdown each. Narrow lanes did not change GETs/bytes. Keep as
an experimental request-cost knob only; avoid selecting a
default from a few saved GETs and variable wall time.
