# MA2022: a shared page hedge, including correlated delay
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Follow-up to
MA2015: at most one extra exact 16 KiB request can give an independent
answer to every waiter for the page. Eight readers choose different
4 KiB slices; signing and exact bytes preserved. Does not mutate or
publish into the existing in-flight cache page. Six alternating pairs.

- With slow bulk and fast page GET, group's median 80.9→23.7 ms
  and slowest 81.0→23.8 ms (medians across waves).
- With both requests delayed 80 ms, grouped median 80.9→83.3 ms
  while still paying the extra GET. Fast bulk triggered no duplicate.
- Original 256 KiB fetch completed in either case. Triggered arm
  increases payload by 16,384 B, exactly one GET per page, not reader.

This is a signed loopback diagnostic, not a default or an estimate
of typical real p99. A deployable version needs a trigger tied to the
kind of wait and bounded load. In correlated congestion, the duplicated
work produced no relief. See [When to Hedge in Interactive Services](https://www.usenix.org/conference/nsdi21/presentation/primorac).
