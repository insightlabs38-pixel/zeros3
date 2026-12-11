# DF71 compact manifest allocation handoff

- [MA1461 exact ZMF4 writer](../MA1461/RESULT.md): standalone tested patch from DF71/72. Bytes, format and producer keys unchanged; 21 native signed write/read pairs and both Linux builds.
- [MA1459 writer controls](../MA1459/RESULT.md): byte-identical encoder and exact-capacity A/B results per shape.
- [MA1458 decoder controls](../MA1458/RESULT.md): isolated full decoder avoids duplicate strings for an identical one-chunk object digest; only a text-sizing part applies to binary-row serving.

- [MA1468 decoder patch](../MA1468/RESULT.md) qualifies narrower text materialization and an exact matching-digest share. The speculative cache representation is excluded. Like the writer, it is standalone and needs a newly generated source stamp if combined.
- [MA1462](../MA1462/RESULT.md) measures whole-call PUT allocation rather than claiming the isolated encoder speed.

- [MA1469](../MA1469/RESULT.md) combines both qualified standalone patches in one ready-to-apply, separately validated artifact.
