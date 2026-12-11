# MA1541: the actual body reader can report useful progress

Shadow-only native experiment. The signed HTTP reader reports
progress after 256 KiB around a wide request's body even when the
caller gives one large destination slice; small reads report on
completion. No policy consumes the signal; signature, range,
response length and byte checks are unchanged.

On the prescribed mixed local trace (32 MiB plus 60 small),
all three views count exactly 35,471,360 B. The usual completion
events give 100% median and p95 absolute error across measured
250 ms windows. Progress reports give 1.3% p95 without throttle
and 7.0% with one ordinary HTTP 429 retry before body delivery.
The small-only trace totals 1,916,928 B and has identical complete
and progress accounting. The local pacer is not a WAN measurement.
