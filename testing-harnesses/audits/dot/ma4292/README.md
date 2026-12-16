# MA4292: dense LIST reuses descriptors; scratch travels better

Factorized signed LIST timestamp loading over 13 real manifest packs:
dense placement, interleaved >8 pack placement, short, delimiter and
empty, with a cold or partly seeded manifest cache. Four LISTs per
normal timing arm, six rotated pairs. Normal/race exact complete XML,
the original cache non-fill policy, and no pinned manifest descriptors
as bytes are sent. No format/API change or staged defaults.

For cold dense ×512 returned objects, page-local descriptor reuse
changes **2,048 → 4** acquisitions across four signed requests.
Interleaved placement remains 2,048. This is borrowing an FD cache
entry, not reducing open syscalls by that amount. Dense CPU sometimes
improves; interleaved median does not reliably improve. Keep the
larger-lifetime FD factor experimental.

Scratch alone allocates **12–13% less** across dense and interleaved
large pages, with exact cache behavior. Cold median elapsed 2.86 →
2.74 ms dense and 2.87 → 2.71 ms interleaved; the partly warm
interleaved control increased 2.85 → 2.96 ms. Keep this as an
allocation result, not a general timing finding. MA4300 will qualify
scratch-only without the longer descriptor lifetime.
