# MA1149: varied RocksDB trailer holdout passed

Two independently generated actual DB-flush tables (plain and Snappy, 32,768 shuffled insertions each, pre-write snapshot held during flush), not SstFileWriter external output. Both native representations had 32,768 trailers with min 257 / max 8,388,609; they run the nonuniform base+32-bit lane, not the constant or 16-bit lane.

- The charged parsed recipe fell **457,752 → 326,680 B** (−131,072 B, −28.6%) in each file. Every trailer value and the stock re-encoded bytes matched; widths and full-width fallback were checked in MA1148.
- Normal and race each served **512 exact packed signed ranges and two whole reads** with no fallback; deep Verify passed. Both recipes occupied the typed cache at the 2 MiB test cap. This does not reproduce the 3 MiB admission-cliff improvement with varied data; MA1148's 512 KiB per recipe reduction was the uniform writer fixture, not this holdout.
- Advance the clean incremental MA1150 artifact behind its own source/producer transition gate. No format or default change and no throughput claim on the holdout.
