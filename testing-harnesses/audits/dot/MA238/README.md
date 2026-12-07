# MA238: Shorten verified packed-page proof while holding native leases

**PROMISING packed-storage preview.** Carry MA237's exact projected
union into an isolated MA235 packed reader. No shortcut through the
reader lease: take the existing exclusive store, writer and reader
locks, reopen the checked locator, verify the entire page union, close,
then release. All raw page reads and original CRC/SHA checks remain.

63 normal-GC runs, three cohorts and a physical mix of loose and
packed files. Old/full and old/A-A use the same locks. Timed held
interval includes Store open, proof and close, not acquisition wait,
GC writeout or fsync after proof.

| History | Heap full → projected | Held ratio | Stock A/A |
|---|---:|---:|---:|
| Actual Git tree paths | 41.10 → 11.02 MB | .546× | 1.042× |
| Stable | 113.10 → 26.40 MB | .483× | 1.089× |
| Wide, mixed flat and paged | 172.53 → 77.34 MB | .767× | 1.040× |

Every checked union and visit count matched. An independent race
repeat found identical issue lists for ordinary damage to the data
of one committed slab in each fixture. The true projected retirement
repeat under race reclaimed 98,304 → 57,344 B, then safely retired
the orphan after fresh loose re-admission. No production integration,
global lock relaxation or new selected engine patch.

See [REPRODUCE.md](REPRODUCE.md) and keep the currently selected
ordinary sweeper MA237 separate from the packed feature preview.
