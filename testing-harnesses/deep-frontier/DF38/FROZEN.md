# DF38 frozen rules (written before confirmation lanes; not edited after they open)

## Correctness (every case must pass; any failure blocks DF38_EFFECTIVE)
C1  F8 E2 managed: backup taken with `remote backup create`, original deletes 2 keys, prunes, gc, collect
    (grace 0/1 s, CLI and online maintenance); restore of the artifact reads 6/6 exact (independent SHA-256 oracle),
    fresh process, remote disk cache off, `verify -deep` OK.
C2  Unmanaged copy control: the same E2 without managed backup still loses data on a legacy/unmanaged store only if
    collection is enabled; on a store without `remote manage`, collect refuses (no deletion at all).
C3  Overlapping and disjoint roots: union of protected objects survives repeated churn + collect; reads of every
    acknowledged version of every root exact; no payload PUT is issued by backup create.
C4  Release one of many: remaining roots intact; after final release and grace, the collector reclaims every object
    no root and no live stub names (remote payload bytes return to the live set's bytes).
C5  Crash table: a simulated crash at every create/release/manage/takeover transition leaves either no protection and
    no acknowledgement, or a committed root that the rerun completes with the same id; never a deletion of a
    committed root's body; reruns converge.
C6  Fail-closed collector: missing / corrupt / truncated / foreign / stale registry, missing or corrupt manifest,
    manifest digest mismatch, epoch/instance mismatch, generation behind the fence, location binding mismatch,
    list/GET errors (403/404/5xx, timeouts) -> zero deletions; F8-001 and F14-001 regressions unchanged.
C7  Authority: reader and artifact roles and unmanaged stores refuse collect; readers and artifacts refuse offload,
    manage, backup create/release; reader `serve` refuses writes. A cloned owner directory (copy) refuses destructive
    work until takeover; after a takeover the previous owner refuses.
C8  Bundles: a bundle with one protected member is kept whole after re-compaction retires it locally; the new objects
    and refs verify.
C9  Restores: reader exact; local restore exact with zero remote dependency afterwards (remote endpoint stopped);
    owner restore (takeover) exact, protects later roots, and its collector never deletes a root's body.
C10 Old binary (DF37 build) refuses a managed store before modifying it; reads a legacy store as before.
C11 Malformed inputs (registry, manifest, inventory, BACKUP.json): no panic, no unbounded allocation, refusal.
C12 Mutants: removing the protected-set check, the registry validation, the fence check, the artifact-role check or
    the F14 reachability gate is caught by a DF38 test.

## Economics (reported, no pass threshold)
E1 Remote requests and bytes of create (per object: one streamed GET; metadata: 1 manifest PUT, 2-3 registry ops).
E2 Collect cost added by protection (1 registry GET + 1 GET per root manifest per collect) and inventory memory.
E3 Physical payload retained vs DF37 (unsafe for copies) and vs grace-only, under mixed churn with 1-3 overlapping
   roots; reclaim after final release.
E4 Local artifact size with and without disposable caches; sparse stubs stay sparse.
E5 Metadata-only scale lane: 10^4..10^6 protected identifiers: manifest bytes, parse/merge time, peak heap.
