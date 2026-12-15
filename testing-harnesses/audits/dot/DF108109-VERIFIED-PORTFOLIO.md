# ZeroS3 audited DF108/109 portfolio

Owner close: `a3312015460ea99e451a681aafd875b38edab760` (read-only).
[Baseline receipt](ma3782/README.md): 377 exact Go/module files, 7
ordinary and 6 race groups without skips, both Linux builds. This is
an independent focused gate, not a replay of the full upstream suite.

## Reusable independently sealed patches

- [MA3788 root FIFO](ma3788/README.md): retain current ticket identity,
  contract live arrays, detach dead prefix under pressure. Exact 24
  signed replays and visible contraction 38,473 to 348; no timing claim.
- [MA3792 ZIP memory](ma3792/README.md): bounded small STORED clip and
  detach only owned units on rejected parsed tables. Authenticated
  ranges, real wheels, normal/race, both Linux. Not the earlier
  broader ZIP throughput composition.
- [MA3810 structural delta base routing](ma3810/README.md): selective
  verified CAR and supported flat TAR reads, with whole/EOF and normal
  producer checks. [MA3784 price](ma3784/README.md): in the controlled
  CARv2 lane, 27.56 to 0.46 MB of logical component fetch per 12 reads.
  [MA3814](ma3814/README.md) found 2.73x logical fetch on dense
  chunked TAR and needless re-reads of already decoded warm bases. Hold
  default integration: [MA3844](ma3844/README.md) fixes already
  decoded reuse and dense intent in these cases, but a synthetic 16 KiB
  scatter still costs 3.74x TAR fetch. A per-base cap is being priced.

- [MA3822 executable publication](ma3822/README.md): split existing
  canonical body and unit table writes. Exact lifecycle, original
  object and producer checks; MA3794 provides separate priced memory.

- [MA3828 wide executable read scratch](ma3828/README.md): request-local
  buffer for wide reads only; exact read/write geometry and unchanged
  sparse allocations. No retained-cache or throughput claim.

- [MA3838 deferred CARv2 trailer](ma3838/README.md): exact replay
  on four public archives, signed clips/whole on three, ordinary/race,
  both Linux builds. [MA3834](ma3834/README.md) shows header-only index
  memo goes to zero and mixed default-cap memo drops from 2.95 to
  0.74 MB, with the same admitted roots and approximate charge.

- [MA3848 no-delta Git root streaming](ma3848/README.md): clean
  full-root path only, real Go/zlib full/REF/OFS holdouts. Both
  verification passes remain. Normal/race and both Linux builds.

- [MA3852 one-stamp memory bundle](ma3852/README.md) combines only
  root FIFO, ZIP retained/range scratch, and executable canonical writes.
  Exact mixed real ZIP/PE cache and 15 ordinary/13 race checks plus
  both Linux builds. This is the qualified composition for those three;
  do not stack their individually stamped patches.

- [MA3854 bounded executable exception hints](ma3854/README.md):
  retain only for at most 16 entries; old authoritative map fallback.
  Exact real PE/compiler with both hint cases, normal/race/Linux.

- [MA3856 bounded cold CAR arrays/assembly](ma3856/README.md):
  separate from trailer deferral; four exact native cases and three
  signed public files, normal/race and both Linux builds. Prior paired
  public wrapped CARv2 allocation 8.25 to 3.50 MB per ten cold parses.

- [MA3832 single checked Git replay piece](ma3832/README.md):
  ordinary/race, real full/REF and eight earlier fixtures, plus valid
  split stream fallback. Separate from Git root-ID memory qualification.

- [MA3864 CAR width](ma3864/README.md): clean allocation-free
  varint-size computation; exact generated/public signed archives,
  ordinary/race, producer, both Linux builds and exact inverse.
  No trailer or retained state change.

- [MA3888 append CAR CID directly](ma3888/README.md): small clean
  whole/range output allocation change, index untouched, native
  public signed holdouts and normal/race/both Linux builds.

- [MA3896 wide-only CAR index sorting](ma3896/README.md):
  typed comparator and fresh-owned row reuse at 4,096+,
  actual public + 4,608-row signed native archive and both Linux.
  Smaller indexes and format unchanged.

- [MA3900 CAR small clip assembly](ma3900/README.md): preserve
  whole-block authentication and one section writer call; only
  partial <=4 KiB output is assembled narrowly. Public signed,
  writer error, ordinary/race and both Linux builds passed.

- [MA3906 one-stamp CAR memory bundle](ma3906/README.md):
  deferred trailer, bounded cold reservation, stateless width and
  append-only CID together. Five ordinary/four race groups,
  public signed exact ranges/whole, both Linux builds and inverse.
  A reusable composition, not additive benchmark numbers.

- [MA3910 reconstruction window scratch](ma3910/README.md):
  preserve exact stock counts and actual B5 relayout, normal/race,
  both builds; no persistent memo or layout change.

- [MA3894 wide reconstruction numeric ranking](ma3894/README.md):
  clean >=4,096 only; exact ranks at the threshold and native B5
  relayout, normal/race, producer and both Linux builds. Separate
  from MA3910 until the MA3920 one-stamp qualification finishes.

Choose a pinned patch separately; these independently regenerated
source stamps are not prepared to stack. Follow-up patches may be
applied with freshly regenerated single owner checks as a new test.

## Verified experimental results

- [MA3794 executable publication](ma3794/README.md): allocation avoided
  35.33 MB on the compiler and 2.24 MB on PE, exact canonical body.
- [MA3800 executable replay](ma3800/README.md): whole compiler allocated
  28.36 to 4.28 MB with identical read/write work. Sparse allocs flat.
- [MA3804 Git replay](ma3804/README.md): single verified zlib piece copy
  removal cut allocation about 33% on both real Git packs. Header
  scratch alone did not justify a patch.
- [MA3818 no-delta Git streaming](ma3818/README.md) and
  [MA3820 zlib holdout](ma3820/README.md): same IDs and verification
  work, allocation 16.45 to 0.277 MB and 1.254 to 0.030 MB. Actual
  delta-heavy variants barely benefited. Clean no-delta-only MA3848
  retains the original OFS/REF loop.
- [MA3806 CAR ranges](ma3806/README.md): large CARv2 header with parsed
  table but cold index allocated 527,544 to 224 bytes with combined
  deferral and geometry. [MA3808 public files](ma3808/README.md) verify
  exact replay and narrower allocation savings on one content family
  in three wrappers. Index-only latency did not improve reliably.

- [MA3836 stateless CAR width](ma3836/README.md) removes heap
  work from range geometry even when the v2 index is already hot;
  the clean public signed qualification is MA3864.
- [MA3842 flat Concat guard](ma3842/README.md) stops at the right edge
  only after checked member geometry. This is measured guard work,
  not a latency result for the entire signed request.

## Holds and current controls

- [MA3802 remote prefix clipping](ma3802/README.md): 64x or 16x
  overfetch on head-only; neither variant recommended.
- [MA3798 late exception lookup](ma3798/README.md): 18–26% fewer map
  checks, no reliable elapsed improvement.
- [MA3812 guarded table restore](ma3812/README.md): actual PE exception
  and ELF/PE function clips exact; whole timing mixed.
- Dense and primed base reads, verified Git leaf streaming, CAR index
  ownership and simplest stateless width are priced separately before
  default recommendations. See branch checkpoint for the active queue.
