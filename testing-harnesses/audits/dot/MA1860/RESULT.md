# MA1860: The sized verifier wins in actual physical scrub, not ordinary Verify

DF79 sealed-pack scrub, two workers, stock versus MA1844's buffer sizing.
Three rotated pairs over each layout; exact full scrub reports and all
54 signed after-scrub reads matched. The store format and all record,
header, index and body hashes were unchanged.

| Physical scrub cohort | Stock allocated | Sized allocated |
|---|---:|---:|
| 20 raw packs, 4 KiB records | 13.57 MB | 8.41 MB |
| 20 DEFLATE packs, 4 KiB records | 12.20 MB | 1.83 MB |
| 4 DEFLATE packs, 256 KiB records | 6.26 MB | 5.44 MB |

On the small DEFLATE cohort, median process CPU fell 18.48→15.15 ms.
This is actual sealed scrub, not the regular deep command: the regular
local `Verify(true)` calls a header-check path, while sealed scrub calls
the payload-verifying scan. It excludes the open metadata segment.
See the [MA1856](../MA1856/) negative control and [MA1849](../MA1849/)
one-output consolidation case before generalizing.

Reproduce with the adjacent launcher/test and MA1844 generator,
pinned DF79, and LR596 corpus. Qualification of the clean patch is separate.
