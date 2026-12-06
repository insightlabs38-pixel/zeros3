# MA173: an explicit version-3 thin archive preview

**Retain the preview, not the default.** Ordinary full and thin writers
are unchanged. The separate preview binds one verified local chunk
from the exact declared base to each beneficial residual record. It
uses the existing XD envelope, with one base, bounded chunk/frame
geometry and exact final SHA-256. The unmodified MA172 reader refuses
v3, and its ordinary v2 export matches the preview engine's default
v2 output byte for byte for the cross-build fixture.

| Native end-to-end, representative P4 receipt | Original → preview wire bytes |
|---|---:|
| cmark tar | 277,969 → 81,078 |
| LZ4 tree | 459,419 → 195,973 |
| jq tar | 958,874 → 129,762 |
| Held-out Litestream tree | 12,697 → 2,155 |

All twelve project/shape cells verified and imported into fresh stores.
Every resulting target descriptor and required digest matched exactly.
Gzip controls were flat except small Litestream gain. The patch probes
one candidate per eligible target and screens oversized or registered
remote-backed sources before planning the sketch. Over-budget/no-base
paths use v2; an explicitly previewed local archive can be v3 even
when it selects no residual, so this is not an automatic format policy.

In the jq tar P4 sample, export cost 52.6 → 241.3 ms while native
verify and fresh import were 14.0 → 12.5 and 17.9 → 17.9 ms.
The reader made 36 residual base requests totaling 3.32 MB, 33
distinct chunks totaling 3.16 MB. These are logical reads, not
device traffic. The cmark tar sample had slower fresh import; single
timings are directional only. Keep the additional base-read and
encoder cost explicit rather than claiming a universal win.

The first run caught a real encoder/decoder contract mismatch: XD's
frame target span is a close hint, not a bound on an unsplit COPY.
The corrected reader bounds complete logical size and frame count
instead and successfully handles long COPY frames.
