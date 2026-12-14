# MA2890 — Validate a sealed authority index before applying without a slice

After DF91's packed resident index and MA2885's exact seal reserve,
the sealed reader still builds a temporary agEnt slice that is
immediately replayed into the winners map. Try validating the
entire CRC-checked table first and then replaying from the same
immutable byte buffer directly into an empty local reconstruction,
without allocating the entry slice. Keep identical frame-order,
tomb and older-group accounting; any unsealed input falls back
to stock. Price a second varint scan against allocation savings
using genuine ext4 DF91 groups. Diagnostic only.
