# DF104/105 history work: integration shortlist
Pinned source b82b981af56f90bbc8201e3eb055948b738b2ffa,
engine blob 379e2843c58b26c3a97af3799f458a923bb302ab.
All outputs below are audit/dot artifacts, not upstream edits.

- [MA3614 bounded versions CLI](ma3614/README.md):
  [exact forward patch](ma3614/sealed-df104-105-bounded-large-version-cli-output.patch).
  Independently verifies exact text and JSON over 4,102 real
  versions. [MA3604](ma3604/README.md) measured formatting
  allocation, not decoder or whole-process memory.
- [MA3620 retention selection](ma3620/README.md):
  [exact forward patch](ma3620/sealed-df104-105-bounded-history-prune-selection.patch).
  No copied pointers on ordinary prefix selections, old
  sequence-order fallback, strict cutoff, shared root safety.
  The plan still returns every requested version receipt.
- [MA3618 memo invalidation](ma3618/README.md): cold path
  and disjoint cache no-ops avoid per-version digest copies;
  immutable generation retry and temp-store prune tested.
  [MA3628 exact clean patch](ma3628/sealed-df104-105-bounded-prune-memo-eviction.patch) passed replay/race and both architectures.
- [MA3624 binary metadata projection](ma3624/README.md):
  strongly positive when almost everything is protected;
  half-by-date is negative. MA3630 tests pinned merged views.
  Not a default or a new persisted layout.
- [MA3616 frame emission](ma3616/README.md): plain visitor
  kept bytes exact but did not materially lower the observed
  heap. [MA3626](ma3626/README.md) measures substantial scratch reuse savings; apply and cutoff durability remain separate MA3634 experiments.

As with multipart, independent patches carry their own
producer stamp against the same baseline. Compose desired
source changes and reattest once, don't stack stamps blindly.

[MA3644 checkpointed PlanHistoryPrune projection](ma3644/README.md)
and its [exact patch](ma3644/sealed-df104-105-projected-prune-history-view.patch)
now pass the larger real archive, race and both builds.
See [MA3630](ma3630/README.md) for the real whole-plan
protected/dense tradeoff; single-key lookup is unchanged.

[MA3646 bounded large-prune frame reuse](ma3646/README.md)
and its [exact forward patch](ma3646/sealed-df104-105-bounded-prune-frame-reuse.patch)
pass actual 8,320-row v1/J2 apply, second-sync cut, and
exact replay. MA3650 is a planned whole-portfolio measure,
not a claimed additive benefit.

Historical DF103 precursors: MA3343/MA3358/MA3371 already
qualified streaming and idle-memo shortcuts; MA3362 and
MA3368 checked ordered and fully protected planning. The
current-owner work adds reusable frame/row scratch, direct
plan-backed warm memo handling and selected-field projection,
rather than inheriting old results or producer stamps.

[MA3648 exact smaller-side retirement](ma3648/README.md)
preserves current/shared roots and the wholesale sentinel;
[clean patch](ma3648/sealed-df104-105-bounded-prune-retired-digest-split.patch).
[MA3650](ma3650/PLAN.md) now queues one whole-plan/apply/reopen
comparison of the clean components under the same immutable
seeds rather than treating their stand-alone percentages
as additive. Read-only all-protected and warm/cold controls
test routing separately.

[MA3652 direct bounded JSON CLI](ma3652/README.md) replaces
MA3614 in this shortlist. The [exact patch](ma3652/sealed-df104-105-bounded-history-direct-json.patch)
keeps compiled 4,102-version outputs exact; MA3640 is the
separate formatter-only allocation receipt.

[MA3650 whole prune comparison](ma3650/README.md) confirms
sparse planning and warm/cold application benefits on real
clones but shows 46% more dense plan allocation. The
unconditional combined route is held. MA3660's bounded
selected-only fallback is a separate experiment, not yet a
solution for dense persisted-row projection.

[MA3658](ma3658/README.md) qualifies the prior retained-version
point projection on this exact owner, including signed retained
descriptors and actual restored bodies. [MA3666](ma3666/README.md)
attests separate pricing on the newer DF106/107 owner; MA3684's
small-row guard is a candidate for that owner, not this patch's
producer stamp.

[MA3670](ma3670/README.md) independently addresses MA3650's
dense planning regression: exact pinned capacity cut the
6.05 MB combined planner to 1.70 MB on the same 8,320-record
fixture; sparse allocation and physical writes did not change.
[MA3686](ma3686/README.md) qualified the [standalone patch](ma3686/sealed-df104-105-projected-prune-capacity.patch),
including disabled verified-page cache. Hold the
full bundle as a default until broader I/O/latency controls.

[MA3688](ma3688/README.md) extends reservation to 65,536
actual histories: with the 16 MiB page cache, allocates
18.48 vs 51.75 MB and keeps the same 256 page reads.
Disabled and 1 MiB caches nearly doubled the page calls
while still lowering elapsed on this host. No physical-I/O
conclusion. [LR935](lr935/README.md) separately holds any
general temporal page summary under overlay and date skew.

[MA3716](ma3716/README.md) found a one-pass alternative at zero app
page cache: 256 checked pages, 27.36 MB cumulative allocation versus
51.71 MB stock. Two-pass remains better at 16 MiB where 256 checks fit.
Measured live checkpoint residency showed every dense arm remained
warm at the kernel level. Do not present checked pages as device I/O.

[MA3732](ma3732/README.md) used the same checkpoint inode opened
by the store, a second descriptor and a child hint. No cold arm
was established, even for an integrity-checked direct read on that
inode. The `read_bytes` and page-count results remain separate.

[MA3726](ma3726/README.md) sealed the narrow [one-pass clean patch](ma3726/sealed-df104-105-zero-cache-segmented-history-prune.patch)
for disabled application cache only. The 16 MiB code path stays as
measured in MA3716; no claim about cold storage I/O.

[MA3748](ma3748/README.md) independently verified the adopted
generation format can be checked in one logical read pass. Whole
open and replay remain separate in [MA3764](ma3764/PLAN.md); neither
isolated direction skipped the whole-file SHA or claimed device I/O.

[MA3764](ma3764/README.md) applied the one-read idea to actual reopen
on the subsequent DF106/107 owner. The 6.26 MB logical saving transfers
to full open with cache disabled, not the default 16 MiB route. [MA3780](ma3780/PLAN.md)
qualifies the separate clean artifact and legacy/recovery behavior.

[MA3780](ma3780/README.md) sealed the separate
[clean cache-disabled open patch](ma3780/sealed-df106-107-zero-cache-one-read-checkpoint.patch)
on DF106/107 after native no-change reopen, corruption and recovery
tests. MA3726 stays pinned to its older history owner.
