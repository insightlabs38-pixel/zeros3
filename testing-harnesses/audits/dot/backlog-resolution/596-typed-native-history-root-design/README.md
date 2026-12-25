# DF158-I1 native portable typed history root: evidence and implementation boundaries

## Actual capability gap
Unit582 used four real source-derived versions across 384 native keys with ordinary overwrite/delete/recreate histories. The native history inventory had 1,497 rows (1,152 archived, 77 deletion-reason rows, 345 current). First/last snapshots missed 768 row manifests; even native snapshots after every phase missed 77 version row manifests and 134,146 raw unique bytes. The exact test-only full JSON history descriptor compressed to 167,559 B, roughly 112 B/row; the native archive content/manifest set already supports deduplication. These are quiescent fixture observations, not evidence of a complete native history root.

## Proposed shape
Introduce a typed portable, immutable history root for an explicitly named bucket/prefix and consistent journal cut. It describes ordered per-key native history rows and the current root when present, not generic S3 delete markers. Deduplicate native manifest records globally using the existing archive record set, then store per-key ordered references rather than repeating manifest identifiers and hash text in every logical row. Keep version identity, archived time, native archive reason, original ordering and current-state distinction. Native metadata and object bytes remain exact, content addressing remains unchanged.

Two use cases should stay distinct:
- Portable history browse/extract: read a selected historical version and inspect original logical ordering without a destination store.
- Native import: preserve original logical identity and ordering as provenance, while explicitly defining destination-local journal ordering and conflict behavior. Do not blindly import an original sequence number into an unrelated journal or replace existing live history. A new-store exact-history restoration, existing-store import and restore-as-current are distinct operations that warrant separate semantics and qualification.

## Required ownership and consistency contract
The actual experiment enumerated a quiescent known-key set; a native history root must capture namespace and history at one coherent durable cut, hold referenced manifests and native chunks for the lifetime of the archive, and preserve existing retention/reclamation guarantees. Use the same authoritative source of current/history membership as native ListVersions and existing snapshot pinning, with a coherent generation boundary. Do not make a sequence of per-key calls stand in for a concurrent root capture. Include delete-reason history and keys without a current root. Keep root counts and catalog membership exact, including manifests referred to more than once across histories/snapshots.

## Independent staged future implementation
1. Native immutable history-root capture and read-only enumeration with current + ordered version records; exact source history receipts before/after ordinary concurrent writes, retention and reopen. Use positive controlled ordinary data, preserve native verifier and existing authority behavior.
2. Typed portable catalog records referring to existing canonical archive manifest/data records; deterministic creation/output ID, complete closure, native and independent portable reader for version extraction. Existing snapshot and volume/tree formats remain readable, with explicit compatibility behavior for the new root kind.
3. Only then define native import into a clean destination, preserve exact originals, version IDs, reasons and logical order; explicitly handle destination-local ordering and namespace conflicts without altering unrelated roots. Test native import + re-export and read-only archive roots separately.
4. Compare full actual archive bytes and metadata memory with first/last and every-phase snapshots, source histories with multiple writes/deletes between snapshot points, high history cardinality and mixed unaffected roots. Price actual history representation, not the JSON reference alone.

Keep this direction as a substantive future individual batch. No new native root, import semantics or persisted descriptor is accepted in unit582.

## Result
- Unit596 DF158-I1 typed history root native architecture follow-through from actual unit582 (1,497 native rows; even every-phase archive missing77 historical rows). Proposed archive root must preserve coherent namespace/history cut and retained manifest membership, native ordered version IDs/reasons/current-state distinction, global existing content/manifest record reuse, and explicit destination-local journal ordering/provenance semantics for future import. Stage portable read-only version extraction before native clean-store import, separate ordinary restore-as-current/merge commitments, verify complete original data and typed roots. No new format or patch claimed, no security or validation change. Owner a09ef74d6b356fcd7e999af3d781603c6b284339. Future individual design preserved; no cumulative work.
