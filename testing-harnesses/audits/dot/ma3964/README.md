# MA3964: conservative space guard keeps the bounded selector honest

Compared stock, exact mask without the guard, and the mask gated
by stock's actual stage fit. The latter returns stock if stock
already had to defer. Should candidate validation see newer
space pressure, it rechecks stock rather than trusting the
earlier availability. This is an experiment, not a default.

In all 10 normal/race fixed-headroom tuples, all live data and
deep reopen matched. In the three MA3950 regressions, the
guarded arm restored stock logical and physical pack totals:

| Advertised stage room | Unguarded extra pack bytes | Guarded extra |
|---|---:|---:|
| 24 KiB | 33,040 | 0 |
| 32 KiB | 24,780 | 0 |
| 48 KiB | 24,780 | 0 |

The abundant control still saved 8,260 pack bytes; both arms
made the same choice there. Real ext4 writes and allocation
blocks, with a controlled statfs headroom seam. No claim about
production pressure prevalence or hot-path stat cost. MA3976
tests the late-pressure/recheck path with a real in-flight
reservation between the two decisions.
