# MA2782: sealed combined authority verifier memory patch

Exact owner engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Zero-fuzz output `f6b0c9ac9e96438203e3d575495662bb34640bf0`.
Use this instead of MA2775, not atop it. MA2771 also touches
the seal reader; composition with it or MA2770 needs a new exact
integration proof. None of these diffs is merged upstream.

Reuse bounded extent bytes and compare seal rows as they decode.
Every trailer and seal is still reread physically; all original
CRC, record and index comparisons remain. No generic decoder
reuse, CRC heuristic, durable format change or new persistent
memory. Official source stamp regenerated, producer hashes exact.

Across [MA2781](../ma2781/README.md)'s 150 exact trials, the
combined form saved about 30% shallow and 35% deep allocation on
the valid 56,832-frame history. It passed the light libarchive
and signed gates, not a blanket latency improvement. The sealed
diff matches those report/file digests and 12 valid-seal comparison
controls. No more than focused qualification is claimed.

Twelve focused race cases, signed shared reads and both Linux
amd64/arm64 builds passed. This was not a full root suite.
