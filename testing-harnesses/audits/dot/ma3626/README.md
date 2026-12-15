# MA3626: reuse synchronous prune frame buffers and rows
Plain streaming remained close to stock. Keeping bounded
output scratch and resetting within-frame row slices cuts
large allocation without changing any frame bytes or order.
Synchronous callback ownership; an asynchronous consumer
would need to copy. Normal and race prove exact ordered
hashes, schema bytes, and stopping on emission failure.

At 240k version rows, repeated stock vs output-only vs
output+row reuse, cumulative allocation MB:
- One key 22.32–23.51 / 12.98 / 1.80.
- Many keys 25.80–26.99 / 15.50 / 1.73.
Heap sampled at same output boundary 67.25 to 46.72 MB
(one key), and 77.67 to 51.23 MB (many keys); both starts
matched within ~128 B. Not a total live-heap or RSS peak,
and no apply/throughput claim. MA3634 checks real journal
and a controlled sync cutoff before clean integration.
