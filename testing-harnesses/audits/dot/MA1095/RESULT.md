# MA1095: exact combined typed Parquet + V2 + Brotli portfolio

[Clean cumulative patch](parquet-decoder-portfolio.patch) against integrated DF65/66 is an alternative to individually applying MA1085, MA1093 and MA1094. Zero-fuzz application recovers the exact tested source SHA. Producer regeneration changed only the whole-source stamp; existing per-kind identity checks passed.

The new real PyArrow V2 + Brotli fixture exercised 48 exact producer frames and 48 natively reconstructed hard-codec V2 segments in the same file. Signed complete and partial reads matched after reclaim/repack and reopen; existing native frame tests and stock parallel replay passed. Five focused and five race tests passed; two extra stock adoption and tier-constraint tests passed normally. No persistent format changes, no production branch changes, and no new combined performance claim. Independent typed-range, V2 and trace savings should not be added.
