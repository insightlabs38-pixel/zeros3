# MA1916: An exact memo for repeated hashes helps only with a cheap gate

MA1907 exact four-chain scanner; compare unattached, always use a small
memo after a prefix, and only use it if the first 256 windows still
cannot fill the bottom-k set. A 64-slot collision is a miss unless the
full old hash equals the incoming value; a validity mask distinguishes
zero from an empty slot. A distinct bottom-k answer can never be
changed by asking about the same previously seen hash again.

| Reader input | CPU ms: baseline / always / gated |
|---|---:|
| Authentic archive | 6.38 / 10.02 / 6.31 |
| Mixed repeated prefix and code | 9.46 / 9.40 / 8.33 |
| Periodic stream | 11.71 / 8.58 / 8.38 |
| Zero-filled 1 MiB | 5.77 / 5.17 / 4.82 |

Four rotated repeats; all authenticated scanned bytes, partial read
cases, memo collision controls and exact bottom-k values matched.
Unconditional caching is rejected. Check the gated design against
actual packed stage outputs and data that becomes diverse after a
repetitive prefix before selecting anything.
