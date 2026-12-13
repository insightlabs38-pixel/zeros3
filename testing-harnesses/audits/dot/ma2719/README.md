# MA2719: Keep only the best bounded source-pack candidates

Repack's existing source-count limit still ranks by the same estimated
benefit and preserves original order for ties. On at least 256 candidates
with a limit at most one eighth of that count, maintain the chosen
positions in a bounded heap and sort only the winners. Other cases
still use the old stable sort. The shortened result no longer pins
the complete input inventory in the bounded path.

Six focused and six race groups passed. In the physical wide test,
270 eligible packs produced the same 12 selected and 258 deferred
packs as full sort. Applying the pass then reopening returned all
180 surviving chunks byte for byte.

| Isolated rank fixture | Full stable sort → top subset |
|---|---:|
| 256 varied, limit 32 | 86.7 → 15.5 µs |
| 2,048 varied, limit 32 | 1.51 ms → 88.7 µs |
| 32,768 varied, limit 64 | 52.96 → 2.02 ms |
| 32,768 tied scores, limit 512 | 47.02 → 2.88 ms |
| 32,768 already ordered, limit 64 | 2.93 → 1.89 ms |

Four in-process medians include copying the common input inventory.
For 32,768/64 the transient allocated volume grows about 13 KB over
the same 5.77 MB input. On this architecture the result retains
11.3 KB of descriptors instead of holding that full 5.77 MB backing
array. This is not a whole-repack timing or storage-policy claim.

Code-only against MA2709 `181564091a87c519b101d643ddbbba4376b92c61`.
Result engine blob: `4c75cc7c922d2abb9282ad00255088394c417d9a`.
