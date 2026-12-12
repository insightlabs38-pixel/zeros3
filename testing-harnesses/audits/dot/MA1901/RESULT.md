# MA1901: Compare prior MA29 root reads against the capped DF79 variant

DF79 stock, MA1896 capped buffer+map, exact older MA29 input sizing
without map reservation, and older input sizing plus capped map.
All native complete Verify reports, root wire bytes and 108 signed
ranges remained exact.

| Fixture | Allocations over the measured load loop, stock / current / old / old+map |
|---|---:|
| 255 B real root | 158 / 158 / 141 / 141 kB |
| 16-member real TAR root | 932 / 639 / 677 / 614 kB |
| 64-member real TAR root | 3,211 / 2,131 / 2,357 / 2,045 kB |
| Wide metadata-only | 28,877 / 18,826 / 22,262 / 18,826 kB |

Three rotated repetitions; tiny read timing was flat to mixed and
wide CPU did not reliably favor one combined approach. MA1896's
fstat-hint cap is narrower, so a variant does not reserve as much
storage for unusually large files before actual bytes arrive. The
two approaches overlap: do not stack them. No new mode or layout.
