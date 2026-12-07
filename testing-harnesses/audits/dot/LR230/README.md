# LR230: basis granularity versus authentic pack allocation

Using LR222's original Lua and nginx release archives and the MA443 overlay, compile native relative translation against unchanged CDC boundaries, uniform 32 KiB, or uniform 8 KiB basis pieces. For every lane fsync the native pack, reconstruct the entire compressed target byte-for-byte, and compare 80 deterministic 4 KiB packed reads. Count requested unique verified basis bytes per read, not disk I/O or elapsed time. The same relative mode and input are used for all three layouts.

| Family | Basis | 4 KiB p95 basis bytes | Pack allocation if shared | Allocation if original CDC remains |
|---|---:|---:|---:|---:|
| Lua | CDC | 278,038 | 442,368 | 442,368 |
| Lua | 32 KiB | 131,072 | 442,368 | 815,104 |
| Lua | 8 KiB | 131,072 | 446,464 | 823,296 |
| nginx | CDC | 632,282 | 1,351,680 | 1,351,680 |
| nginx | 32 KiB | 294,912 | 1,355,776 | 2,641,920 |
| nginx | 8 KiB | 114,688 | 1,376,256 | 2,662,400 |

For nginx, 8 KiB cuts p95 source work by 82% for +24,576 B in the shared pack, but would add 1,310,720 B if the old CDC layout remained. Lua shows no p95 improvement going from 32 KiB to 8 KiB. This is a layout experiment, not a new format or proof that the authority GC will drop the old layout. The next gate is native authority plus physical collection, not another in-memory size estimate.

Related: [The Price of Random Access](https://arxiv.org/abs/2609.16731). Reproduce on the exact MA443 overlay with LR220–222 helpers/files and the included native test (see imports and evidence for the run).
