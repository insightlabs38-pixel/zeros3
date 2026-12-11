# DF71 compact manifest allocation handoff

- [MA1461 exact ZMF4 writer](../MA1461/RESULT.md): standalone tested patch from DF71/72. Bytes, format and producer keys unchanged; 21 native signed write/read pairs and both Linux builds.
- [MA1459 writer controls](../MA1459/RESULT.md): byte-identical encoder and exact-capacity A/B results per shape.
- [MA1458 decoder controls](../MA1458/RESULT.md): isolated full decoder avoids duplicate strings for an identical one-chunk object digest; only a text-sizing part applies to binary-row serving.
