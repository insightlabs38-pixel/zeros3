# MA2717: Sealed whole-verification bookkeeping patch

Apply `bounded-whole-verification-bookkeeping.patch` only to the sealed
MA2705 source, blob `c0384497b24ef7e1b7c8ce029e976dab1ad9135a`.
The combined, regenerated result is
`93d57e925c1334131fa4edbb52558437a5573709`; raw patch application
matched the prepared result byte for byte.

Contains MA2709 (reuse grouping scratch), MA2712 (store temporary
digest indices in the final reference array), and MA2713 (bounded
result ring when no read is shared). It leaves cache admission,
whole-object checksums and pack format unchanged. The source map
and source stamp were regenerated; producer closure checksums match.

**Native qualification:** 11 focused groups and seven race groups
passed, including exact grouped schedules, window limits, differing
worker counts, post-scan damage, and both loose and packed layouts.
Linux amd64 and arm64 binaries built. See the raw test and build
receipts; those do not establish whole-command speedup.

The issue collector, pooled hash states, alignment and alternative wakeups
are not selected here. Whole-CLI paired timing and a separate remote-tier
holdout are independent follow-ups. No owner branch was modified.
