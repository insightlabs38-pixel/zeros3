# DF104/105 multipart integration shortlist
Source: b82b981af56f90bbc8201e3eb055948b738b2ffa;
exact engine Git blob 379e2843c58b26c3a97af3799f458a923bb302ab.
Audit artifacts only. No production branch changed.

1. [MA3580 prefix worker scratch](ma3580/README.md) is the
   strongest independent allocation candidate. Use the
   [exact patch](ma3580/sealed-df104-105-bounded-prefix-worker-pack-scratch.patch)
   plus its signed replacement/race/reopen checks.
   [MA3582](ma3582/README.md) verifies whole signed workload
   allocations drop 38–44% across three controlled shapes;
   elapsed mixed.
2. [MA3558 paging](ma3558/README.md) is independent of prefix
   reuse and expiry. Use the [exact paging patch](ma3558/sealed-df104-105-bounded-multipart-pages.patch).
   Signed page behavior is exact; the wide late-page method
   allocates 35.8 to 3.37 MB per 12 calls. Wide first-page
   allocation is flat.
3. [MA3562 combined expiry](ma3562/README.md) substitutes
   for MA3552 + MA3536. [Exact patch](ma3562/sealed-df104-105-bounded-oldest-grouped-expiry.patch).
   [MA3554](ma3554/README.md) checks real allocated loose
   blocks and 128 to 8 barriers at equal oldest cohort.
   It does not claim lower ordinary fast-sync elapsed or
   power-loss recovery; actual process cuts are MA3533.

Held: MA3566 grouped preaggregation is sensitive to group
density. MA3570 digest-text reuse is lost in repeated-stock
spread. MA3572 all-codec pipelined scratch slows compressed
ranges; the separate [MA3584 raw-only patch](ma3584/sealed-df104-105-bounded-raw-assembly-slot-scratch.patch) passed ordinary/race and both architectures as an independent alternative. Real-release composition MA3586 remains pending. The
stamped independent patches are each against the same
original engine; compose source changes and reattest
producer once rather than stacking the generated stamps.

[MA3598 combined prefix + raw assembly](ma3598/README.md) and
[exact forward patch](ma3598/sealed-df104-105-bounded-prefix-and-raw-assembly-scratch.patch)
are now available as a one-stamp substitute for MA3580 and
MA3584. [MA3586's five arms](ma3586/README.md) show why their
savings are not additive on real release archives.
[MA3592 detached paging](ma3592/README.md) is the optional
successor to (not an extra patch on top of) MA3558.

[MA3612 snapshot XML](ma3612/README.md) and its
[exact forward patch](ma3612/sealed-df104-105-bounded-page-snapshot-xml.patch)
are a separately qualified MA3558-based paging alternative;
[MA3600](ma3600/README.md) prices the signed wide-page savings.
MA3612 and MA3592 both include MA3558; recompose only the
wanted extra changes and restamp once if combining them.

[MA3632 optional wide completion validation](ma3632/README.md)
and [exact patch](ma3632/sealed-df104-105-bounded-wide-multipart-completion.patch)
are independent of XML/paging/expiry/scratch. [MA3608](ma3608/README.md)
measured foreground contention under a valid synthetic
wide snapshot loop, not end-to-end giant multipart operation.
The error immediately after preflight is still a tradeoff.
