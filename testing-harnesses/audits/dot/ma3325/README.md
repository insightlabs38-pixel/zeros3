# MA3325: Size the signed DF99 import buffer to decoded bytes

One-line allocation change only. It preserves the exact
1 MiB maximum wire frame, remaining tail bytes, chained
signature and zero terminator. No shared buffer pool change.

Five emitted wire cases checked exact byte extents, total
length, content and the terminator: short, one less, exact,
one more, and two full frames plus remainder. The actual
authenticated server suite also passed equivalence, mixed
partition, lost reply, partial failure and protocol handling.
Seven groups normal/race, exact forward/inverse and both
Linux builds. [MA3317](../ma3317/README.md) measured two
temporary blocks at 2.10 MB→0.25 MB combined for the 37-object
signed fixture, without a reliable whole-pass time win.

Exact owner `be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`;
stamped engine `71f2a3fbadc8283c319c8cb05e220cc192b3c84f`.
[Forward](sealed-df99100-rightsize-df99-signing-scratch.patch)
and [inverse](reverse-df99100-rightsize-df99-signing-scratch.patch)
are independent, not stacked. [Normal](raw/focus.log) · [Race](raw/race.log).
