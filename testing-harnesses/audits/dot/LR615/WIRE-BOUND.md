# LR615: Large per-file space savings do not carry to the whole index

`node wire-model.mjs` round-trips the exact retired ID order/membership
using unsigned delta varints, run pairs, or an ordinal bitmap on 131,072
ordinals. Charge a hypothetical 64-byte format envelope and round files
to 4 KiB. Use the real catalog row size (44 bytes). Posting runs and
other stage/filesystem data are excluded, so these are upper bounds.

| Retirement geometry | Raw file bytes | Best rounded alternative | Upper bound on catalog + retired file saved |
|---|---:|---:|---:|
| Sparse stride | 2,716 | 4,096 | 0% |
| Half, striped | 262,144 | 20,480 | 4.01% |
| Half, random | 261,944 | 20,480 | 4.01% |
| Half, clustered | 262,144 | 4,096 | 4.28% |
| Nearly full | 507,860 | 8,192 | 7.96% |

At half retirement even an impossible zero-length replacement would
save only 4.35% of these two files. The real total would save less after
posting runs, indexes, incumbent generations and allocation are charged.
Keep the original format; prioritize streaming and same-format work.
This does not model CPU, lifecycle compatibility, or physical device I/O.
