# MA2108: sparse-history reader portfolio

Baseline DF81 commit `4074ce8cc838b1dfee37962979978d1adcefa1ea`,
engine `35aa81b3156f777d4d929b35fd3ea93998caff60`.
Qualified output engine `ca62a7c210e7910cb6360053f972427711bbd260`
with exact synthetic wide-offset fixture
`e94c9ffeb7ff6e0edba7010c5b7e0e0d20f33bcd`.

This replaces the alternative MA2094 combined patch, not a patch to
stack on top of it. It retains the exact dictionary views and fallback,
local frame backing charge, and narrow/wide compiled offset selection.
It adopts the conservative MA2095 reservation range (64–2,048 pieces,
digest batching from 256) plus MA2105 lazy prefetch workers and MA2106
lazy segmented compiled-cache histories. All shapes preserve digest
verification, worker/eviction semantics, and persisted bytes.

Apply once to the pristine pinned baseline with the included portable
script. Source and producer stamps are generated together. No new
performance claim: see MA2072/MA2081–82, MA2096, MA2100, and MA2103–04
for bounded performance, allocation, and retained-heap measurements.
The journal scratch study is independent and not included.

Qualification passed 144 exact envelope/layout rows, 54 signed
lifecycle responses, 11 focused and nine race test groups (including
windowed sharing and concurrent purge), both Linux architectures,
and a fresh pinned application. O/P stamps were generated once.
