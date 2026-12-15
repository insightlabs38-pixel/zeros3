# MA3884: shared response bandwidth exposes four-slot false-hint cost
180 ordinary and 72 race subcases preserve exact output, counted
GETs/bytes and no outstanding origin slots. Loopback sets 10 ms
per-request setup and allows 4 KiB per shared token. Demand end
is measured before waiting for the full admitted background drain.
Current default demand readahead, adaptation and hedging are
disabled here to isolate the explicit prefetch. MA3902 compares
against those knobs enabled; no deployment or direct p95 claim.

At four slots, five ordinary paired medians (no-tail vs bounded):

| Shared pace | Correct prediction | Wrong prediction |
|---|---:|---:|
| Unpaced | 21.59→11.00 ms | 10.78→10.99 ms |
| 4 KiB/ms | 36.95→24.13 ms | 15.85→19.37 ms |
| 4 KiB/3 ms | 58.49→49.89 ms | 22.80→34.89 ms |

The bounded correct case won every round in all cells; the bounded
wrong case lost every four-slot round under either shared pace.
Wire remains 48 KiB on the correct case and 16→32 KiB on the wrong
case. Four admitted slots do not remove shared-byte contention.
No tail mode becomes default; don't cancel shared pending fills from
a single caller merely because its next operation was different.
