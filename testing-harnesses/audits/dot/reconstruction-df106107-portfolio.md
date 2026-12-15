# DF106/107 reconstruction audit

Read-only owner `4064266c79cff4e8998e370d24894d95fe975aaa`,
engine `eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d`.
These are audit/dot artifacts, not upstream changes.

- [MA3662 owner gate](ma3662/README.md): all 375 Go/module
  inputs, 12 ordinary checks, 11 race checks and both Linux
  builds. Initial missing gzip fixture restored exactly.
- [MA3664 verified literal cursor](ma3664/README.md): warm
  repeated internal reads improved, no measured traffic or
  heap reduction. [MA3680](ma3680/README.md) qualified
  the [narrow patch](ma3680/sealed-df106-107-bounded-verified-literal-resume.patch)
  on exact signed serving, race, and both builds.
- [LR934 restart spacing](lr934/README.md): keep the dense
  index. A modeled 563-byte saving cost 39–52% timing on
  the scattered exact 4 KiB trace; no store format change.
- [MA3666 historical-point lookup](ma3666/README.md): the
  prior projection transfers strongly for persisted chains
  of eight versions or more; singleton regressed and warm
  overlay timings did not uniformly improve. [MA3684](ma3684/README.md)
  qualifies the [small-row guard](ma3684/sealed-df106-107-guarded-retained-version-point-projection.patch)
  with exact signed descriptors, restores, race, and both builds.
- [MA3668 ZIP scratch](ma3668/README.md) and [MA3690](ma3690/README.md):
  the [qualified whole-only patch](ma3690/sealed-df106-107-bounded-whole-zip-replay-buffers.patch)
  passed signed authority serving, race and both builds.
- [MA3672](ma3672/README.md): large STORED ZIP entries, retaining
  whole per-segment read verification before producing bytes.
  [MA3698](ma3698/README.md) qualified the [standalone patch](ma3698/sealed-df106-107-bounded-stored-zip-copies.patch)
  with native large-entry and signed authority coverage.
  [MA3694](ma3694/README.md) separately measured a 4 KiB clip
  previously reading into a 16 MiB window. [MA3706](ma3706/README.md) qualified
  the [narrow bound](ma3706/sealed-df106-107-bounded-stored-zip-read-ahead.patch).
- [MA3674](ma3674/README.md) and [MA3678](ma3678/README.md): exact
  Zstd chain work and separately bounded sparse head memory.
  Tests price source parity, not format changes.
  MA3678 routed zero actual sampled ranges; MA3696 prices a
  [MA3696 size-based guard](ma3696/README.md) exercised two of
  ten ranges and saved allocation, but did not improve time.
- [MA3676](ma3676/README.md) and [MA3682](ma3682/README.md): avoid
  singleton frame prefetch and discard validated-but-unused ZIP
  directory parse tables, respectively. MA3682 is a modest
  cold-only result. MA3676 removed the observed singleton
  work; [MA3702](ma3702/README.md) qualified the
  [clean signed route](ma3702/sealed-df106-107-prefetch-verified-frame-roster.patch).

Standalone patch stamps should not be stacked blindly.
Recompose source and attest once before recommending any
cross-patch bundle. Be explicit when isolated measurements
don't include signed serving or whole-command work.

[MA3692](ma3692/README.md) held the dedicated tiny predictor
pool after actual route activation failed to pay. MA3708
tests a shared-pool alternative rather than adding a second
resident table pool by default.

[MA3708 shared predictor pool](ma3708/README.md) independently removed
full clears but had no transferable time or allocation win. Keep current
pool behavior; no persistent format or default change.

[MA3710](ma3710/README.md) held narrower DEFLATE read-ahead: exact
range bytes and fewer logical plaintext bytes, but more reader calls
and no consistent time or memory win. [LR936](lr936/README.md) separately
prices existing raw metadata ownership. [MA3718](ma3718/PLAN.md) and
[MA3720](ma3720/PLAN.md) test two independent costs, scheduling copy-only
jobs and re-parsing an already-checked skeleton during a cold clip.

[MA3712](ma3712/README.md) qualifies a [single composed patch](ma3712/sealed-df106-107-qualified-reconstruction-composition.patch)
for the five narrow reconstruction changes. Use this over stacking
standalone producer stamps. [MA3714](ma3714/PLAN.md) measures the combined
cost independently before claiming an end-to-end improvement.

[MA3718](ma3718/README.md) held raw ZIP scheduler bypass despite
fewer jobs/allocations; whole authentic elapsed results did not transfer.

[MA3720](ma3720/README.md) removed the repeated skeleton parse on actual
cold clips; warm/raw stayed on their original routes. [MA3734](ma3734/PLAN.md)
qualifies the narrow allocation-only patch, without new persistent cache.

[MA3724](ma3724/README.md) measured the ZIP backing charge gap in
both actual wheel tables but held the policy change because it caused
more reparsing under pressure. [MA3740](ma3740/PLAN.md) separates the
independent seeker's retained lifetime from admission accounting.

[MA3714](ma3714/README.md) confirmed that the composed build retains the
large STORED allocation/demand gains. It also found slower signed short
medians on the separate optimized ZIP fixture, so no signed latency
recommendation. [MA3746](ma3746/PLAN.md) tests fresh and warm metadata,
rotated arm position, and loopback versus in-process signing.

[MA3734](ma3734/README.md) sealed a separate [cold skeleton patch](ma3734/sealed-df106-107-cold-zip-skeleton-capture.patch)
for the pinned owner. It is a narrow cold-allocation candidate, not an
additional default on top of the stamped MA3712 bundle.

[MA3722](ma3722/README.md) verifies a distinct representation-cache
lifecycle fix: bounded quiet FIFO tickets while preserving signed
root replacement. [MA3752](ma3752/PLAN.md) will produce the exact clean
copy-compaction patch; [MA3744](ma3744/PLAN.md) separately prices recycling
its backing, so costs and correctness are not conflated.

[MA3740](ma3740/README.md) reproduced the distinct orphan seeker
backing in two original wheels. [MA3754](ma3754/PLAN.md) measures
actual retained heap; [MA3756](ma3756/PLAN.md) broadens the already
qualified composition's adjacent native functional checks.

[MA3752](ma3752/README.md) sealed the [clean ticket patch](ma3752/sealed-df106-107-bounded-root-cache-tickets.patch)
on the exact owner, with broader cross-format/race checks. This fixes
quiet stale tickets and newer root eviction, not every form of Go
queue retention or admission pressure.

[MA3754](ma3754/README.md) confirmed that the orphan's reachable
backing affects retained Go heap even after full collection, with
equal headroom control. [MA3770](ma3770/PLAN.md) isolates the narrower
useful case without changing any admission or budget.

[MA3758](ma3758/README.md) qualifies the trade for the clean root
ticket patch: no warm lookup allocations, but about 262 KB more
retained memory at 16,384 stable roots. This is distinct from
the clear quiet-churn bound in MA3722.

[MA3744/MA3760](ma3744/README.md) held the first shrinking variant
then qualified its corrected native in-place bound. [MA3776](ma3776/PLAN.md)
will independently qualify the exact alternative patch before recommending it.

[MA3746](ma3746/README.md) did not reproduce the first large short
signed slowdown across balanced controls. The all-DEFLATE middle
range still merits a work-counter audit; [MA3778](ma3778/PLAN.md) separates
the codec/authority work from transport before attributing it.

[MA3766](ma3766/README.md) independently verified concurrent identity
on the clean root stamp. [MA3768](ma3768/README.md) prices a second
lifetime issue: a detached FIFO suffix retains less actual heap
after pressure from other cache entry kinds. It remains separate.

[MA3770](ma3770/README.md) seals the [narrow orphan-seeker patch](ma3770/sealed-df106-107-bounded-orphan-zip-seek-units.patch)
for this owner. No charge or admission change. [MA3772](ma3772/PLAN.md)
checks default-budget reachability with controlled wide metadata.

[MA3772](ma3772/README.md) additionally verified that the clean
bounded ZIP seeker patch activates at the actual default 96 MiB
budget on a controlled wide-metadata archive, not solely at an
artificially small cache. It does not establish real-world prevalence.

[MA3756](ma3756/README.md) passed the expanded affected-path gate
on the exact MA3712 source after restoring immutable fixtures:
26 ordinary groups and nine race, zero skips. It is not a
full-suite or general signed-latency result.

[MA3776](ma3776/README.md) sealed and tested the in-place
alternative instead of stacking it on the copied clean patch.
[MA3788](ma3788/PLAN.md) ports the selected root FIFO improvements
to the actual newer owner under one fresh stamp.

[MA3778](ma3778/README.md) found equal authority work in every
measured short/medium lane of the exact same recipe. It closes
the measured-work question, not all possible runtime timing cost.
