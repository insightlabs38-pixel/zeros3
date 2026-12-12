# MA1923: Proved all-zero sketch blocks eliminate redundant rolling work

Build the full native index on exact DF79 + MA1907. The candidate
uses cheap samples only to reject most nonzero blocks; a complete
zero-byte count is mandatory before eliding duplicate windows.
The already processed head covers crossing windows and one all-zero
window. Every source byte is still read and fed to SHA-256. All
36 fixed-generation catalog and posting receipts were exact.

| Normal PUT workload | CPU ms: stock / gated memo / proved zero skip |
|---|---:|
| Authentic | 54.28 / 55.27 / 53.57 |
| Repetitive prefixes, varied body | 54.20 / 57.50 / 54.54 |
| Genuine long zero extents | 92.60 / 91.20 / 17.84 |

Four rotated repeats. Zero-extent stage median wall fell 94.26→20.12 ms;
the other two layouts showed no material shift. This is not a shortcut
based on file holes or storage hints, and does not read fewer bytes.
Targeted exact patch qualification follows.
