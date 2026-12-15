# F37 frozen hypotheses, arms and scoring

Frozen before any held-out run. Everything under `raw/dev/` was produced
before this file existed and is development data: it shaped the hypotheses
below and is never scored. Anything added after this commit is labelled
`post-freeze` in the README and in its result rows.

## Engines

- Pin: research/next 619728c8156c3cf814211c0eee9e356c83e35194, read-only.
- Patched engine: the pin plus `patches/01-repair-lost-manifests.patch`, built in
  a disposable worktree. Head 398d6efaf plus the same patch is a cross-check only.

## Held-out data (not built or looked at before this freeze)

| Name | Source | Kind | Build |
|---|---|---|---|
| ho-redis | github.com/redis/redis, first-parent history of the default branch | real | 30 evenly spaced versions, `tests/` and `deps/` excluded |
| ho-curl | github.com/curl/curl, first-parent history of the default branch | real | 30 evenly spaced versions, `tests/` excluded |
| ho-syn | the synthetic family of the dev store, seed 2 | SYNTHETIC | 4000 objects, log-normal sizes (median 128 KiB, sigma 1.6, cap 32 MiB), 12 steps, modify 0.05, delete 0.01, add 0.02 |

Every store is built the same way as the dev stores: keep 3 versions, seal and
converge maintenance 4 times per step, the lab test `TestF37Build`.

Held-out failure layouts use seeds 101 to 110 (dev used 1 to 11).

## Hypotheses and bars

Each bar is decided once on held-out data. A hypothesis that misses its bar is
reported as refuted, with its numbers.

**H1 Lost inline manifests are repairable with patch 01.** For every single-pack
deletion on every held-out store, `zeros3 repair -from PEER` with the patched
engine exits 0, its post-repair verify passes and the unpatched pin binary's
`verify -deep` of the result passes. Bar: 100% of cases. Reported alongside: the
share of the same cases the pin engine fails (prediction: every pack that
holds an inline manifest record).

**H2 Incumbent peer repair is bound by full-store scans, not by round trips or
transfer.** On ho-syn (about 2 GB), damage `packs:4`, patched engine, 3 repeats
with distinct seeds. Bar: the probe's deep findings scan plus deep verify are at
least 60% of the incumbent's median wall time at 1 ms delay, and raising the
delay from 0 to 10 ms raises the incumbent's median wall time by less than 25%.

**H3 Targeted repair is much faster with the same final state.** Arms
`incumbent`, `incumbent-aa` (an A/A copy of the incumbent), `scoped`,
`scoped-full`, `scoped-demand`, interleaved in rotated order, same damage per
repeat, on ho-syn with damage `packs:4` and `corrupt:20` at delays 1 and 10 ms,
3 repeats each (seeds 101 to 103), readers on. Every arm must pass the untimed
gate (full deep verify plus every oracle read). Bars, each on the paired median:
- `scoped` wall time at most 0.5 of `incumbent`, and its CPU time at most 0.5.
- `scoped-demand` time to first read of the first affected object at most 0.5 of
  `incumbent`.
- `scoped-full` (scoped repair followed by the incumbent's full deep verify,
  timed) wall time below `incumbent`.
- Noise check: the claim stands only if, on every repeat, the scoped/incumbent
  ratio lies outside the range of the incumbent-aa/incumbent ratios plus 10%.
Guarantee stated with the result: `scoped` deep-checks only the closures of
the roots it repaired and checks presence everywhere; it relies on a scrub
report (the damaged pack paths) for corruption it cannot see by presence.
`scoped-full` gives the incumbent's guarantee.

**H4 At the same redundancy budget, size-aware coding loses far fewer objects
than replication on stores whose packs are small.** `f37sim fail`, final
inventory of each held-out store, budget 0.25, 200 trials per class, seeds 101+.
Compare `sizeaware-rs2` with the best of `rep-age`, `rep-fanout`, `rep-live` (the
best per class, which favours replication). Bar: on every held-out store whose
largest pack is at most 25% of pack bytes, the probability that a single-pack
loss loses any root is at least 0.2 lower for `sizeaware-rs2`, and at least 0.2
lower for a two-pack loss. Stores whose largest pack exceeds the budget are
predicted to miss this (geometry bound) and are reported, not scored.

**H5 The model predicts physical repair exactly.** `f37sim phys` on the final
held-out stores, arms `sizeaware-rs2`@0.5 and `stream-rs2`@0.25, losing 1, 2 and 3
packs, seeds 101 to 103. Bar: in every case the model's predicted unrecovered
bytes are zero exactly when every rebuilt pack is byte-identical to the
original, and the pin binary's `verify -deep` passes exactly when nothing is
unrecovered.

**H6 Pack-keyed coding pays for repacking churn; chunk-keyed lazy coding pays
much less.** `f37sim life` on each held-out history. Bar: on both real
histories, `rs2x8-pack-eager` costs at least 3 times the I/O per final byte of
`rep-pack`, and `rs2x8-chunk-lazy` costs at least 40% less than
`rs2x8-pack-eager`. Reported with the dead bytes it keeps pinned.

**H7 (modelled only) A second independent domain matters more than any local
code.** `f37sim mc`, risk sets low, mid and high, 3000 years, budgets 0.25 and
0.5. Bar: on every held-out store and risk set, `domain-xor` cuts expected
logical bytes lost per year by at least 10 times more than the best local
scheme at budget 0.5. The risk rates are assumptions, not measurements; this
is marked modelled, and the physical second-domain claim is evidence-blocked
(no independent second domain exists in this environment).

**H8 Encoding is cheap.** `go test -bench Encode` in `code/protect`, 5 runs.
Bar: RS(8,2) encodes at least 0.5 GB/s on one core of this machine.

## Integrated qualification of the final candidate

The patched engine runs the repository's repair, scrub, verify and sync tests,
the new tests in the patch, and the focused race run. No full root suite and
no authority-race lane, as the assignment says.
