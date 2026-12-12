# MA1924: Size run proof buffers and avoid a typed directory that will be discarded

Four native file layouts with actual writer/CRC/SHA output; exact
identity, maximum ID and bounded queries matched with either retained
or on-demand decoded directory. Compare stock, size buffer, omit
dead directory and both. A discarded typed directory does not remove
the raw bytes or any of their checks.

| Postings / prefix | Allocations per run open, stock→both |
|---|---:|
| 16 / 0 | 66.1→4.7 kB |
| 4,096 / 8 | 68.4→50.9 kB |
| 65,536 / 12 | 103.0→84.5 kB |
| 262,144 / 16 | 606.8→336.4 kB |

Open CPU on the large fixture was ~5.21 ms either way, based on four
rotated medians. This rechecks the MA53-era buffer line and separates
directory lifetime; it does not change which query runs keep their
directory or render unverified lookups possible.
