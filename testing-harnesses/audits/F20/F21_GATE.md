# F21 gate

**Verdict: GO (narrow, falsification first).** F20 close SHA: the `F20 close: COMPLETE` commit on
`audit/df-f7-f14`, which adds this file (`git log --diff-filter=A --format=%H -- testing-harnesses/audits/F20/F21_GATE.md`).
Source pin a87a40f (DF39 close). F20 left no CRITICAL or HIGH finding of its own; F8-002 HIGH is carried (F20-H07).

## What F20 found about physical reuse

- In-order version histories: keeping pruned versions buys later arrivals nothing. No-prune control on dev:
  +3.25 MB final allocation and +21.4 CPU-s at epoch 19 for no byte gain; holdout (frozen H9 PASS): +0.32 MB
  (+0.74%) and 13.6 vs 9.9 CPU-s at epoch 19 (`raw/lanes/lanes.tsv`, `raw/holdout/holdout-verdicts.tsv`, F20-009).
  The newest retained version is always the best base for the next arrival there, so pruning loses nothing.
- Real release chronology is not in order. Registry publish times for the 23 npm packages F18 to F20 fetched (chosen
  for other reasons): a keep-last-2 prune by key removes the natural delta base (highest earlier-published lower
  version) of 132 of 3,673 stable releases (3.6%; 285 at keep-1, 71 at keep-3), every one a same-major arrival on
  an older maintenance line while a newer line is live. 97 of the 132 are in five packages: react 29 of 142,
  express 25 of 244, typescript 16 of 169, protobufjs 16 of 191, axios 11 of 144; nine others have 1 to 8 each and
  single-line packages none (`raw/lines/lines.tsv`, `lines-arrivals.tsv`; metadata only, no content).
- Analytical reuse (F20's own question) does not substitute: a cached sketch or delta option of a pruned base cannot
  reconstruct it (F20-010), so the bytes of such an arrival depend on physical retention or on a live base.
- Repack and compact invalidate only 35 analysis entries (+2 CPU-s, F20-005): no evidence of a large
  layout-destruction cost on these traces. Physical repack churn was not measured.
- Analytical identity is not the obstacle across releases: 0 of 20,726 same-key cached entries changed across 13 of
  15 upgrades DF24-DF39 (F20-004), so F21 need not retain physical state to save analysis a small artifact could
  save; the analytical-only alternative it must include is the plan cache with output-based identity (F20-I021).

## The distinct F21 hypothesis

On histories with several live release lines, a small disposable reservoir that keeps the newest pruned version of
each still-active older line (not all old bytes) lets maintenance-line arrivals delta against their natural base,
saving more stored bytes than the reservoir's byte-time costs, against the counterfactual of the best base that is
live anyway (the newer line's versions) at equal retention semantics. Physical retention is the subject; F20's
analytical cache cannot answer it.

The lead depends on how releases map to keys. It applies where one key's version history interleaves release
lines under keep-last-N (or where a cleanup deletes all but the newest N published versions of a package); a store
that keys each line or each version separately and never prunes them keeps the natural base live, and the lead
does not arise. Step 1 states the layout it models and does not generalise beyond it.

## Informative experiment

1. Falsification first, small: for the five packages above, the members that change per release, chronological
   replay by publish time with keep-last-2: arrival bytes against (a) the pruned natural base, (b) the best live
   base, (c) CDC only, with the real engine's optimizer and exact read-back. If (a) - (b) summed is under 1% of
   those arrivals' bytes, or the reservoir's byte-time exceeds the gain at every storage/CPU weight in a stated
   panel, close NEGATIVE without building more.
2. Only if 1 leaves headroom: a bounded reservoir (admission = newest pruned version of a line with a release in
   the last k months; eviction under a byte cap), counterfactual and oracle on a fresh holdout of other multi-line
   packages, with promotion and purge semantics as the F21 prompt requires.

## Overlap, headroom, feasibility, credits

- Overlap: DF41 (convergent planning, destination pricing), DF43 (proportional resources), DF44 (codecs) do not
  retain pruned bytes; F19's prune re-root repair (DF41's) repairs bases still live, not pruned ones. No
  substantial overlap; reconcile at F21 claim against whatever DF41-44 closed.
- Expected headroom: bounded and concentrated. At most the bytes of 3.6% of releases in the probed set, up to 20%
  of releases for react-like packages, and only the difference between natural and live-base deltas. Step 1
  measures it before anything is built; a negative is likely enough that the plan stops early on it.
- Feasibility: high. F19/F20 fetch, trace, lane and read-back tools carry over; per-package member downloads are
  bounded (sampled versions, no whole tarball histories).
- Credit uncertainty: unknown. No credit telemetry is available to this session, so abundant credit cannot be
  assumed. F21 must check execution capacity (disk, memory, a conflicting lease) at its claim, run step 1 alone
  first with bounded downloads (sampled members of the five packages), and publish a paused checkpoint with resume
  commands if capacity runs short. Nothing beyond step 1 is authorised by this gate without step 1's result.

## Why not HOLD or NOT_WARRANTED

F20 is complete (frozen holdout run, every hypothesis evaluated). The lead is not dominated: whether a newer line's
version is nearly as good a base as the maintenance line's own predecessor is unmeasured, and the experiment that
settles it is small and decisive. It is also the most favourable realistic case for physical retention found so
far; if it fails, F21 records where retention does not pay in this engine.
