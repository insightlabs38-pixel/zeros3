# LR524: the cost of independent frames includes codec selection

[The Price of Random Access (Sep 2026 preprint)](https://arxiv.org/abs/2609.16731)
measures frame-density tradeoffs across formats on one corpus;
the author notes the curves can move with other data. We transfer
the **question**, not its reported density or speedup, to ZeroS3.
The [Zstd seekable format notes](https://github.com/facebook/zstd/blob/dev/contrib/seekable_format/README.md)
also separate seek granularity from compression and table costs.

[MA1570](../MA1570/RESULT.md) adds a mechanism that a simple
fixed-codec comparison would miss: 16/32 KiB LZRC frames can make
a whole record choose independent DEFLATE instead, losing native
restart access while still storing more. Some source-object and
ELF data instead move along a real space-versus-range Pareto
curve. Wider frames can be denser; their selected proof unit can
more than erase the gain on sparse reads. A pack-backed experiment
must include fallback choice, table/dictionary bytes, and measured
remote traffic after verification. No new representation proposed.
