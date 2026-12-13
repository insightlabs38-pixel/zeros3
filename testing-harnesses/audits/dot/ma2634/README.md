# MA2634: seal final DF88 guard add-ons together

Apply only to the already sealed MA2622 frame cap. Combine
point guard and restore sequencing (local point sync,
ordinary and authority replica point writes, and directory
recovery of previously existing objects) with inode checks
and bounded source scans. Apply the same negotiated live-key
guard to ordinary native replica batches (MA2637). The point guard uses MA2600’s
identity-only descriptor projection; old peers can still
return the full compatible descriptor. No initially-absent recovery policy
experiment, alternate hinting policy, or new format is included.

The ordinary ambiguous initially-absent path remains unchanged;
consult MA2630 before taking automatic create recovery as an
end-to-end guarantee. This bundle is independent of any future
decision about unresolved absent keys or namespace replication.

The combined engine passed 21 focused and 12 race tests, plus
CGO-free Linux amd64 and arm64 builds. The signed authority
holdout observed sequence 5, a deliberately restored sequence
9 remained current, and the neighbor bytes matched. The
stamp regenerated only the source map and source identity;
producer closure checksums stayed unchanged. The additive
patch was reapplied with zero fuzz and compared byte-for-byte
against the validated engine. Apply it after MA2622, not as
a direct patch on stock DF88.
