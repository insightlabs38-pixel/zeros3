# DF49 applicability check while upstream is active

Inspected upstream d8f23846bb2f859011fc180ac75151ccd60f8242, an **active** checkpoint, not a final qualification. The audit remains pinned to closed DF48. This is a transfer guard for a future rebase, not an upstream defect report or an indication that a proposed patch is merged.

## MA346: preserve graph-aware full census

The existing DF48 fast path enumerates keys directly from live.chunks and live.manifests after a sparse threshold. In DF49 those tables hold only transient roots whenever live.g is non-nil. Persistent roots are in live.g, reachable through live.has / live.hasManifest. Transient-table size could look sparse even with many persistent live records. Porting MA346 mechanically would miscount a resident single-level pack in that case. DF49's current fallback does not make this mistake: usageCountsFull uses live.has, and maintPackUsages uses packUsagesForState as its independent census when checking incremental decisions. The accounting itself is for planning; DF49 separately re-derives what to carry before condemnation.

When DF49 closes, keep MA346 under an explicit live.g == nil guard. Leave graph-backed census and the independent comparison on their original full walks until a separate graph-aware representation and proof are tested. Add regression fixtures for a single resident locator level with empty transient tables and nonempty graph roots, then with an overlapping journal reference and inline manifest. Check exact per-pack records, stored/logical bytes and candidate classification against the full census; repeat after a delta and forced fallback. Scope inspection only so far; no active source was patched or tested.

## Other likely transfer points

- MA341–MA344 touch the full-scan observer/mark paths: retain DF49 snapshot fingerprint and recorded root/UUID insertion during the fallback rebuild, including history, and measure those optimizations on fallback rather than claiming they speed incremental graph marks.
- MA347–MA352 and MA354 modify pack-index load/proof and span decode symbols outside the current graph patch. Reapply and requalify independently after closure. No change requested on the three protected branches.

Cross-check the final upstream source: this note is not a replacement for the final pinned audit.
