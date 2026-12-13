# MA2667: selected audit fixes on integrated DF89/DF90

Read-only owner pin `690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`,
engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Apply `df89-df90-reviewed-audit-overlay.patch` to its `zeros3.go`
with `patch --fuzz=0 -p1`. Sealed candidate engine:
`40d7acc3f55b9286b34db09e0e532ff48fba8462`.

Order: MA2615 (Verify/recovery), MA2622 (frame memory), MA2634
(publication/metadata guards), MA2658 (metadata projection and window
sizing), MA2662 (shared remote client lifetime), MA2660 (point local-file
preflight), MA2663 (one sync-plan digest table). All 87 production hunks
matched exact context on the newer source. Old generated map/stamp hunks
were omitted and regenerated once; producer closure digests are unchanged.
The sealed patch was replayed byte-for-byte with zero fuzz.

The owner tests were matched by blob hash, including their revised root
support file; audit-specific test files are added for focused qualification.
Latest lifecycle, sorted restore, canonical bundle encoding, snapshot
memo and graph marks, and sync/remote controls are exercised.

Excluded: the optional selective source projection (MA2661), the
prefetch and config-probe prototypes (MA2664/MA2665), and the sparse
projection cutoff experiment (MA2666). This is a candidate patch for
`audit/dot`, not a merge or a write to the owner's branches.

**Qualification:** 16 focused test groups and eight race-detector groups
passed. Producer identity passed; CGO-free Linux amd64 and arm64 built.
This does not claim a full-suite run or additive performance gains.
The single-file patch is ready to try on the exact owner pin. The
original launcher and scoped receipts are included.
