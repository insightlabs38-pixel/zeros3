# MA1956: A separate zero-scan wrapper is still not universal

Keep stock B7 rolling loop separate from the exact zero proof.
Four rotated trials using the same physical fixtures and level-zero
control as MA1955; every sketch, normalized region and level matches.

| Stream trace | Stock CPU ms | Inline word proof | Separate wrapper |
|---|---:|---:|---:|
| Source-patched sparse file | 213.12 | 179.02 | 176.47 |
| Earlier false-zero probes | 224.66 | 215.60 | 218.91 |
| Last-page nonzero control | 218.30 | 215.98 | 216.90 |
| Ordinary archive | 211.76 | 212.89 | 254.27 |

The wrapper worsened the ordinary archive median. The inline
variant differs from stock little on this stream control but
had a different ordinary in-memory outcome in MA1955. Keep as
an exact prototype, not a general default. No file reads skipped.
