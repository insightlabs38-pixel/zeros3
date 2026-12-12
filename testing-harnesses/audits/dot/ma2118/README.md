# MA2118: exact DF81 reader, journal and source portfolio

Pinned branch commit `4074ce8cc838b1dfee37962979978d1adcefa1ea`
and source `35aa81b3156f777d4d929b35fd3ea93998caff60`.
Candidate source `c4c95cb1c8e3e2258ebd7fbc8a1d4d29409b61a5`
and exact wide-offset test fixture
`e94c9ffeb7ff6e0edba7010c5b7e0e0d20f33bcd`.

Apply this **instead of** the MA2108 reader-only bundle if the two
standalone additions are wanted: MA2113 journal binding scratch and
MA2117 producer-source copy elision. It includes the original exact
reader views, offset fallback, frame-charge accounting, 64–2,048
piece reserve bound, lazy pin workers and segmented cache histories.
One set of source stamps; no persisted format or verification change.

The independent measurements belong to the scoped reports: warm
dictionary allocation, cold/sparse compiled cache, small sealed J1
cursors, and first producer identity per process. There are no
whole-engine latency or throughput claims for stacking them.

Qualification: 144 exact envelope/layout comparisons, 54 exact signed
lifecycle responses, 14 focused groups, 12 race groups, fresh pinned
application and both Linux architectures. The combined qualification
includes sealed reopen, concurrent seal/purge, and windowed sharing.
