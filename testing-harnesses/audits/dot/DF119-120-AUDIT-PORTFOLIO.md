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
- [MA4576: guarded manifest reply sizing](ma4576/README.md). Declared
  295 kB replies cut allocation 37%; unknown and large replies stay on
  the old path. No SHA or publication change.
- [MA4580: bounded restore directory listing](ma4580/README.md).
  Exact fsync coverage/order and DF119 recovery checks. The standalone
  [wide roster](ma4568/README.md) allocation win is not a packed-store
  latency claim.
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

## Tested prototypes, not engine defaults

- [MA4584: signed equal-worker manifest batching](ma4584/README.md).
  384 point requests -> 16 or 89 (two absence rates); all outputs
  exact. Loopback only; protocol negotiation/publication not changed.
- [MA4582: signed parity ranges](ma4582/README.md). 1.31 MB / 96 GETs
  versus 8.39 MB / eight full-stripe helper GETs. Output SHA enforced;
  no persistent repair. Range grouping is a separate experiment.
Every qualified patch names its exact owner, reverse patch and receipts.
Do not stack independently stamped producer hunks. No patch is merged
back, and no auxiliary wire format or upstream policy is adopted.
