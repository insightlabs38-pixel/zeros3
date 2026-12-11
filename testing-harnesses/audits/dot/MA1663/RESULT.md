# MA1663 | Reserve plain list contents and reuse the emitted cursor string

On stock DF77/78 compare no changes, a first-page-only contents reservation (min of known bucket count, max keys, and 1,000), cursor reuse alone, and both. No up-front reservation for a delimiter, prefix or continuation. Reuse exactly the string already returned for each emitted row/group; no change to the pagination state machine.

48 native list calls per result (plain, prefix, delimiter, and continuation), with and without an overlay suffix. All 72 exact result digests and all 144 signed object/list controls matched. Combined allocated bytes fell 10,250,168 → 9,828,864 without suffix, and 10,270,536 → 9,848,880 with suffix; about 4.1%. Most of that is the bounded reservation; cursor reuse was only about 4 KiB across 48 calls on each lane. Wall medians improved but CPU was noisy. Not a production patch yet; MA1664 tests page-owned decoded entries separately.
