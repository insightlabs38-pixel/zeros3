# MA519 measured: exact unit bytes are enough for the concrete buffered reader

Over exact selected MA511, 48,384 physically checked 1 and 4 KiB ranges with same input/recipe/root/offset identities, four authentic DuckDB/PyArrow files and mirrored order with same-binary alias. **Allocated bytes fell 11.4–28.5% in all 14 lanes**, including Parquet Zstd paths that don't hit the earlier modeled frame extent. Short ranges revisiting multiple pages could avoid more than one 64 KiB buffer. Selected 4 KiB examples:

- HAR128, modeled: 563,598 → 499,248 B per read.
- HAR128, unaffected by the modeled extent: 406,032 → 340,510 B.
- PyArrow Zstd, modeled: 923,958 → 718,999 B.

CPU was usually lower, but some paired measurements moved in both directions; same-binary aliases reach +51% in one lane. Do not infer a universal latency gain. The memory change is deterministic; matched aliases are flat in bytes. Nine standalone verified Zstd files, true multiblock controls, exact EOF classification, producer guard and all 17 existing recipe witnesses matched. The selected stack does not change until independent ordinary plain controls and race, vet and standalone build complete.
