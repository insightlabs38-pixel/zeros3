# MA1616: read expected-size native multipart pages into private scratch

Both arms include MA1614's exact writer sizing and verified
per-leaf digest slab. Test a reusable input buffer for existing
page comparisons and for verified reader leaves. Use the already
known expected size; if it does not match, go through the
incumbent bounded file read. The reader keeps index bytes separate
from the mutable leaf input; checks and durable writes are unchanged.

| Refs | Writer allocated bytes (five) | Reader allocated bytes (five) |
|---:|---:|---:|
| 128 | 91,240 -> 57,080 | 121,888 -> 90,408 |
| 1,024 | 660,840 -> 418,040 | 918,048 -> 677,928 |
| 8,193 | 5,236,632 -> 1,876,600 | 7,240,704 -> 3,883,240 |
| 32,768 | 20,907,080 -> 6,862,800 | 28,764,672 -> 14,731,984 |

At 32,768 references, relative to the original MA1614 baseline
both steps cut writer allocation about 82% and reader allocation
about 62%; observed allocated storage and page hashes are unchanged.
These are synthetic reference rosters using real page files,
not whole-upload CPU, current resident memory or a format result.
Qualify exact signed uploads and journal replay before publication.
