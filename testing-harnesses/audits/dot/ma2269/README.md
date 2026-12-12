# MA2269: Hold out mixed SQLite layouts before selecting the sparse shortcut
Integrated DF82/DF83; three independently generated, quick-checked databases
with real mutations and three versions each. Compare 1 KiB pages with
interleaved zero-heavy rows, 16 KiB pages with a clustered zero-heavy
region, and an actually populated 16 KiB control. Four balanced rotations
with two identical stock labels, fixed 256-byte tiles, and the per-buffer
gate. The 48 native index stages kept exact catalog/run bytes, content
verification lengths, and restores.

| Fixture | Adaptive chosen buffers | Adaptive vs stock A / B CPU | Remaining wall vs A / B |
|--|--:|--:|--:|
| 1 KiB interleaved | 13/18 | 0.828× / 0.836× | 0.784× / 0.789× |
| 16 KiB clustered | 15/18 | 0.569× / 0.599× | 0.369× / 0.384× |
| 16 KiB populated | 0/18 | 1.082× / 1.113× | 1.079× / 1.077× |

Remaining wall is total minus timed source reads/content verification, not
a pure kernel. Both mixed-data cases improved in all four pairs. The populated
case unexpectedly drifted 8–11% even when no slab chose the new path. Do
not make this a default based on the discovery corpus. MA2271 repeats with
per-kernel and per-probe time and more identical-stock pairs.
