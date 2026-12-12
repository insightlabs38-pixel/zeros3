# MA2201: Compact index accounting across mixed real stub sizes

32 actual offloaded-pack indexes, 298,032 serialized bytes total, each 1,616–34,096 bytes. Hold cap at 25%, 50%, and 80% of that aggregate. Replay four generated access shapes with three seeds, 825 operations per arm. All 118,800 verified lookups returned the expected kind and exact payload. Count retained bytes of wire and backing arrays, not allocator rounding, keys, maps, or whole-process memory.

- Existing layout and wire accounting: median peak real backing about 22–23% above the charged cap; taking full stock backing as the charge increased reparses at every tested pressure.
- Compact layout and unchanged wire accounting: exactly the stock wire-charged parse counts; peak median backing only 1.9–2.3% above cap. This is a reason to qualify the layout independently.
- Compact layout and full backing charge: measured backing stayed within all tested caps, but median reparses increased in 9 of 12 shape/cap combinations. The largest relative increase was 49 to 52 parses in skew-small with 80% cap; the largest absolute increase was 190 to 199 in skew-large with 80% cap.

This is an access-shape experiment over real indexes, not production access telemetry. None of these caps exercises the existing exception for a single oversized entry. Keep the compatibility-preserving compact layout; don't change default eviction/charging based on these synthetic traces alone.
