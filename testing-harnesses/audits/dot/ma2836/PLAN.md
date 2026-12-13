# MA2836: preserve direct lookup while pricing compact raw indexes

MA2835 found that 43-byte packed rows had a point-decode cost and
anchor groups were far worse on point probes. Compare a 44-byte row
that decodes both 24-bit lengths and the codec from one machine word,
and an all-raw 40-byte row that can omit the equal logical length and
implicit codec. The raw-only arm asserts its eligibility on every row.
In both cases retain the entire digest and absolute offset.

Use the same two full native physical packs, stable point ordinals
and sequential scan as MA2835. Price literal bytes and exact comparison
before any format proposal. Neither new row scheme is a stored format;
no change to real pack IDs, SHA verification or network code.
