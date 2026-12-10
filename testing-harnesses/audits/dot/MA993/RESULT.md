# MA993: avoid retaining the ordered executable unit table in the reader

Pinned integrated DF65/DF66 `097a411a` (engine Git blob `ad201b7b`). Interleaved baseline and four arms on stock Go ELF (20,751 unit hashes) and Windows gofmt PE. Each arm reconstructed the complete original image, checked digest, and matched the baseline unit count. All 1,600 timed native signed ranges and 200 warm primers returned exact original bytes; the timed route counters confirmed native replay. Fresh means a new engine representation cache, not a cold filesystem.

Four paired runs, median allocated-byte ratio to stock:

| Independent arm | ELF fresh small | PE fresh small | PE warm wide / full prefix |
| --- | ---: | ---: | ---: |
| Discard only ordered unit slice | 0.757–0.768 | 0.870–0.882 | 0.999 / 1.000 |
| Raw scratch reuse | 0.997–1.000 | 1.000 | 0.999 / 1.000 |
| Region scratch reuse | 0.997–1.000 | 1.000 | 0.940 / 0.960 |
| Combined | 0.757–0.766 | 0.870–0.882 | 0.941 / 0.959 |

Retain only the first candidate for clean qualification. It avoids a material 118–130 bytes per 1,000 allocated bytes on PE and 232–243 on ELF for small fresh reads, without changing the cache budget, byte format, validation, or lookup map; warm reads gain little. Region reuse had only a PE-wide allocation signal, and this stack regressed PE fresh wide wall time; isolate only if stronger independent measurements warrant it. Raw scratch has no material case here. Timing varies substantially, particularly the first ELF round and PE tail; no timing win claimed.

Reproduce with the integrated pristine engine/root tests, Go 1.27, the linker-independent MA990 fixture build, `generate.py`, `ma993_test.go` under `ma993/src`, and `run.sh`. Run `python3 summarize.py raw/matrix.log` for paired B/N/wall/max ratios. Timed wall is the four measured reads as a group; max is within that group.
