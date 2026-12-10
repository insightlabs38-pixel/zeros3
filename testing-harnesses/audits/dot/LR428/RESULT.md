# LR428: idle window reservation fails the tight metadata-only control

3,240 exact native signed responses on the six Parquet/SST fixtures and 12 persisted Concat roots, no eligible window traffic, no fallback, deep Verify, no cached/decoded window bytes or hits/misses. Same compiler/cache policies as LR426, three counterbalanced rounds. Ordinary build; no RSS or production traffic claim.

- At **4 MiB total**, reserving 1 MiB for windows reduced settled SST hits 51→17, leaving Parquet and root hits unchanged. Median paired CPU **1.26×**, allocation **1.73×** vs all metadata. Reserving 2 MiB erased all three metadata hit lanes: CPU **2.12×**, allocation **2.63×**. Allocation penalties repeated in all pairs.
- At **8 MiB total**, either reservation kept metadata hit counts and allocation pairs close to control (0.973–1.044×); ordinary CPU showed no consistent practically relevant penalty.
- Do not make the 4 MiB split a default. It depends on recurring eligible archive reads. LR429 checks shard-budget admission at smaller reserves; LR430 compares recurrent and single-use windows on pinned official curl/nginx release archives.
