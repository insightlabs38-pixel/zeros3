# MA3071 · Generic namespace comparators held

All 132,617 byte/string pairs agreed exactly, including unsigned byte
order, embedded NULs, and invalid UTF-8. Stock, stock-control, Go byte
and string comparators, and a length-gated hybrid ran at equal call
shape on Go 1.27.0.

On ordinary common-prefix probes stock took 19.3 ns and allocated
nothing; the byte and string alternatives took 40.1 and 28.5 ns with
48 bytes allocated. Early mismatches were 4.8 ns stock versus 36–40 ns
with the generic calls. The long common-prefix case fell from 194 to
148 ns with string compare but allocated 512 bytes each time. The
hybrid kept the underlying allocation on long keys.

No switch. MA3074 measures direct language comparisons and bounded
stack-word probes. These are kernel timings, not a LIST or point-read
speed estimate.
