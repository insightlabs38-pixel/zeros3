# DF119/120 audit portfolio

Read-only owner: `4b7e0994261e6f816ebd23e873824d4ab6fb2f01`.
Base engine blob: `dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a`.
[Baseline](ma4562/README.md): 391 exact files; 18 affected tests normally
and under race; two Linux builds. This is not a full authority run.

## Qualified standalone patches

[MA4590](ma4590/README.md) combines the three independent backup
changes below (scratch, directory walk and inventory paths) in one
fresh stamp. All 18 affected owner tests plus a genuine packed holdout
passed normal/race, both builds and exact inverse. Apply this bundle
or the constituent patches, not both.

- [MA4564: sparse backup scratch](ma4564/README.md). Preserves both
  link proofs and the durability barrier. [Packed holdout](ma4578/README.md):
  29% / 51% / 37% less process allocation for capture / linked / restore,
  unchanged verified bytes; tmpfs and no general latency improvement.
  [MA4628 actual ext4](ma4628/README.md) reproduces the allocation
  direction in both modes, with mixed timing and retained blocks at parity
  to within one 4 KiB block.
- [MA4576: guarded manifest reply sizing](ma4576/README.md). Declared
  295 kB replies cut allocation 37%; unknown and large replies stay on
  the old path. No SHA or publication change.
- [MA4580: bounded restore directory listing](ma4580/README.md).
  Exact fsync coverage/order and DF119 recovery checks. The standalone
  [wide roster](ma4568/README.md) allocation win is not a packed-store
  latency claim. [Native ext4 control](ma4602/README.md): 8,192 files
  9.81→3.20 ms median for the directory walk alone, unchanged fsync order.
- [MA4586: compact offload index + verified overlap sharing](ma4586/README.md).
  Current-owner single stamp, exact signed reads and budget; no prefetch
  policy changes.

- [MA4588: owned inventory paths](ma4588/README.md).
  1.109 -> 0.534 MB retained for 8,192 real paths; no clear CPU win.
  The six affected DF119 ordinary/race groups and Linux builds passed.

- [MA4594: registry capacity guard](ma4594/README.md). Refuse an
  oversized registry before persisting intent or replacing it.
- [MA4600: bind consumed inventory](ma4600/README.md). Match the
  exact verified stream against the recorded digest and size.
- [MA4618: monotonic registry membership](ma4618/README.md). Removes
  the validation map; 3.49 MB fewer allocations in the wide isolated
  validation control, not a whole-operation claim.
- [MA4620: release retry retention](ma4620/README.md). Keeps the
  just-acknowledged ID with a bounded roster. Existing release/recovery
  and isolated cap controls passed; the [signed cap holdout](ma4638/README.md)
  passed both modes including actual requester exit.
- [MA4624: single-copy root insertion](ma4624/README.md). 7.69→3.42 MB
  allocated in the isolated 32,768-root test; unaffected 64-root control.

- [MA4626: exact inventory and verification scratch](ma4626/README.md).
  Single-stamp composition of MA4600 and MA4598; apply it instead of
  stacking its components. Two exact plus nine owner checks and both builds.

- [MA4644: registry portfolio](ma4644/README.md) combines MA4594,
  MA4618 and MA4624 under a single stamp; excludes release retention,
  encoder and proof alternatives. Thirteen groups normal/race.

## Tested prototypes, not engine defaults

- [MA4584: signed equal-worker manifest batching](ma4584/README.md).
  384 point requests -> 16 or 89 (two absence rates); all outputs
  exact. Loopback only; protocol negotiation/publication not changed.
- [MA4582: signed parity ranges](ma4582/README.md). 1.31 MB / 96 GETs
  versus 8.39 MB / eight full-stripe helper GETs. Output SHA enforced;
  no persistent repair. [MA4606 grouping](ma4606/README.md) changed
  clustered helper requests 96→24 without reading extra bytes, or
  96→8 with 256 extra bytes; no request reduction on scatter.
  [MA4640](ma4640/README.md) paced signed validation: the broad scatter
  arm reversed as bandwidth tightened; no generic bridge rule.
- [MA4608: early manifest batch admission](ma4608/README.md).
  36.42→1.86 MB batch-source reads with identical requests and fallback;
  [MA4634](ma4634/README.md) also tested indexed sources: 124 packed rows;
  bounded indexed reads restore 19 requests versus 143 for point fallback.
- [MA4614](ma4614/README.md) and [MA4616](ma4616/README.md): real ext4
  allocation for loose and packed manifests and after survivor pruning.
  Tiny packs save 3.8 MB before pruning but scattered survivors can pin
  six times the loose allocation. Neither changes the reader.
- [MA4630: bounded ext4 replacement](ma4630/README.md). At 256 scattered
  survivors, batches of four cut transient extra blocks 98,304→24,576 B
  with the same four outputs; keeping four live clustered packs beat all
  rewrites. Lab only.
- [MA4610](ma4610/README.md) and [MA4612](ma4612/README.md): full signed
  proof I/O stayed exact. Plain-pack no-tail allocation 38.0→1.91 MB;
  genuine bundle ring 14.60→1.15 MB in separate tests. Standalone
  qualifications passed [MA4650](ma4650/README.md),
  [MA4652](ma4652/README.md), and [composed MA4662](ma4662/README.md).
- [MA4622: exact root wire capacity](ma4622/README.md). 10.78→4.79 MB
  allocated in a 65,536-entry encode with exact bytes and mixed timing.
  [MA4642](ma4642/README.md) independently passed signed integration,
  both Linux builds and the exact inverse.

Every qualified patch names its exact owner, reverse patch and receipts.
Do not stack independently stamped producer hunks. No patch is merged
back, and no auxiliary wire format or upstream policy is adopted.
