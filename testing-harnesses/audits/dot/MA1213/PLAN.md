# MA1213: clean whole-only same-bundle page-coalescing candidate

Keep the original pack-by-pack fallback untouched for partial reads,
small RAM caches, busy read-ahead and plans whose page charge cannot
fit as one sweep. Reuse the existing signed request/fill/page-proof
dispatch without introducing gaps, format fields or admission rules.
Qualify ordinary full, interior and local prefix paths with bundled and
unbundled archives at 2/8/64 MiB under a fixed-delay loopback origin.
Normal/race, producer identity and both Linux builds. No configured
default is changed outside the independently reusable patch.
