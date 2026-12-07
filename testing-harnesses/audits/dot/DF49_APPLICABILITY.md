# DF49 applicability check while upstream is active

Inspected upstream d8f23846bb2f859011fc180ac75151ccd60f8242, an **active** checkpoint, not a final qualification. The audit remains pinned to closed DF48. This is a transfer guard for a future rebase, not an upstream defect report or an indication that a proposed patch is merged.

## MA346: preserve graph-aware full census

The existing DF48 fast path enumerates keys directly from live.chunks and live.manifests after a sparse threshold. In DF49 those tables hold only transient roots whenever live.g is non-nil. Persistent roots are in live.g, reachable through live.has / live.hasManifest. Transient-table size could look sparse even with many persistent live records. Porting MA346 mechanically would miscount a resident single-level pack in that case. DF49's current fallback does not make this mistake: usageCountsFull uses live.has, and maintPackUsages uses packUsagesForState as its independent census when checking incremental decisions. The accounting itself is for planning; DF49 separately re-derives what to carry before condemnation.

When DF49 closes, keep MA346 under an explicit live.g == nil guard. Leave graph-backed census and the independent comparison on their original full walks until a separate graph-aware representation and proof are tested. Add regression fixtures for a single resident locator level with empty transient tables and nonempty graph roots, then with an overlapping journal reference and inline manifest. Check exact per-pack records, stored/logical bytes and candidate classification against the full census; repeat after a delta and forced fallback. Scope inspection only so far; no active source was patched or tested.

## Other likely transfer points

- MA341–MA344 touch the full-scan observer/mark paths: retain DF49 snapshot fingerprint and recorded root/UUID insertion during the fallback rebuild, including history, and measure those optimizations on fallback rather than claiming they speed incremental graph marks.
- MA347–MA352 and MA354 modify pack-index load/proof and span decode symbols outside the current graph patch. Reapply and requalify independently after closure. No change requested on the three protected branches.

Cross-check the final upstream source: this note is not a replacement for the final pinned audit.

## Active confirmation handoff, Dec 7 07:38Z

DF49's active [confirmation heartbeat](https://github.com/insightlabs38-pixel/zeros3/commit/bc1fc46048933e268f6c91444df7a61a9040fb1c) reports h49 R1–R10 passed; sweeps are still running and the lease remains active. This is not a closed baseline. The native one-versus-eight read-order ablation in [MA369](MA369/README.md) independently supports keeping canonical order: after planning cost, sorting loses to eight handles in the warm case.

The active eight-handle type uses pack state plus an eight-element table, not the audit overlay's single h.f/h.pack fields. When reapplying the audited proof-window fast path, the window must match the actual current file pointer for that exact pack and pack state. Keep proof/work buffers operation-scoped once per handle owner, not multiplied across eight files. Requalify seal/reopen errors, active generation replacement, alternate physical copies, and FD ceilings before selecting. MA378's decoded-only catalog path does not change project/graph-backed scans that don't call it. Neither the bundle/delta selection series nor the metadata packing research should be reported as a DF49 graph speedup.

The later [active large-sweep checkpoint](https://github.com/insightlabs38-pixel/zeros3/commit/7cb3abdacc704a2c57c50f0fef5c28a42dc7dc29) explicitly records D49-I3/I7. [MA398](MA398/README.md) preserves the unchanged full file read and expected SHA binding, but removes repeat decode for already validated singleton closures in an isolated closed-DF48 native test. This is a safer first measurement than replacing reads or changing the eight-pass bound. Do not use active graph slot ordinals as durable references; resize and delete can change position. Native graph integration, physical-copy fallback parity and full-mark comparisons await upstream closure.

## Active one-million-object sweep, Dec 7 08:11Z

[Checkpoint 76536e0](https://github.com/insightlabs38-pixel/zeros3/commit/76536e0b60084d0e98c49b230eb8d0dc0c3e8f9a) records completed sweeps and says qualification is next; it is still active. One million unchanged objects went from 5,859.8 to 263.6 ms on the second no-op, while 1% changed went from 5,949.4 to 496.9 ms. A full rewrite forced an incomplete-namespace-log rebuild (24,080.4 vs. 18,530.8 ms, 8,187.9 vs. 6,275.6 MiB cumulative allocation). The low-churn wins and high-churn losses warrant separate treatment. Warm no-op still read roughly 125k manifests, consistent with the one-eighth rotation. Existing loose-chunk checking, physical-copy fallbacks and rotation windows stay unchanged. No integration or protected-branch changes.

## Active root-qualification checkpoint, Dec 7 09:00Z

[41bd40c](https://github.com/insightlabs38-pixel/zeros3/commit/41bd40c96b8579529e53a3708dff205ec4fd3c5a) records 2,047 root passes and 248 skips; authority qualification is still pending. No transfer. The read-only [anchor matrix](indexes/ACTIVE_DF49_OVERLAP.tsv) compares full original DF48 function source text to this DF49 checkpoint. Late optimizer, ZIP and grouped log anchors are byte-identical; the packHandles opener changed and graphMark is new. Identical pack census or read helper text does not imply identical surrounding semantics, since their types and callers changed. After closure, prioritize separate late CPU patches and regenerate producer identity against the actual new source; keep graph census and handle borrowing under the previously mapped gates.

### Later read-only coordination
At 09:15 UTC, research/next was still active at a1bc01163924580309ecdb02ae31ee68abf6aa86. That update consists of authority-test qualification and classifying graph tests as CDC-baseline-specific: the authority hook gives every manifest a body, precluding admission to DF49's live graph. This is a test premise, not evidence that the frozen Gear boundary function changed. DF49's lease was 09:54 UTC; no audit overlay was ported. Duet F23 claimed 6fd76458fc9c37a3ede393d9382e357c5df2355f on DF48 to study signed HTTP under a shaped proxy. Dot's replay studies remain on native local components or explicitly modeled I/O, not duplicating that facility.
At 09:25 UTC, research/next was still active at f7c698558878feefa972094e14cccddce81789a0. The worker restart interrupted its second authority attempt; upstream is rerunning. No engine file changed in that checkpoint and no audit code was ported.
