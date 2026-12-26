# Typed portable stage intent extension

Independent design for DF206 remaining replicated-stage semantics. Existing #359 native object-stage portable intent is intentionally object-only. The distinct local Prepared token commits local manifest identities and typed root IDs/generations/commitments. A portable intent must remain a comparison receipt, never an authorization token or a substitute for the local commit guard.

## Canonical typed semantics

A volume's ordinary VolumeDigest is SHA-256 of all logical bytes. It must remain unchanged. A domain-separated sparse identity may instead commit a fixed header (logical length and required block geometry), followed by strictly ascending nonzero block byte-offset and SHA-256 pairs. Final partial block length follows from header size; absent pairs mean all-zero logical bytes. Assuming collision resistance, two such receipts are equal exactly when their normalized nonzero block contents/positions and header geometry agree. This identity is not the ordinary full-byte SHA and does not imply matching allocation state. Use native ordered Extents, skip holes and explicit zero extents only for byte identity, verify actual data blocks and omit all-zero data blocks; hash data read in bounded windows, not one remote round trip per block.

A second receipt commits normalized native extent offsets/lengths and zero/data flags. It distinguishes explicit allocated zeros from holes even when the logical byte receipt is equal. For stage replay that claims exact storage-visible volume semantics, include both receipts plus exact volume note digest and required geometry. An explicitly byte-only equivalence mode is a different statement. Native Verify/CheckRoot still establish actual content availability and storage proof; portable semantic equality is not a durability certificate.

For a file tree, use the existing native FileTreeReader.Digest semantic definition: ordered paths, file type and mode, ownership, modification timestamps, targets, exact body digests, first-visible link ordinal, device numbers and xattrs. Inode numbers and physical chunk topology are not portable identities. Exact metadata matters; independently created but otherwise same files may have different mtimes. Make any weaker normalization an explicit separate comparison, not an automatic equivalence.

## Pairing local roots

Two stores may use different UUIDs to denote equivalent application roles. A portable stage receipt can bind an explicit role label or the documented ordered typed participant position, together with kind and both expected base and staged result semantic receipts. Do not put local IDs into the portable hash; return them separately for audit/replay. Order-based role binding is only sufficient when callers already align participant roles. Never infer that equal data implies equal target resource authorization.

The expected base root is the exact generation/commitment recorded in StageRoot, not the current live target. Verify that immutable base can still be opened. The prospective staged result is a separate exact immutable source generation. Local StageCheck/commit remains responsible for current target drift, source mutation and exact Prepared validation.

## Coherent acquisition and lifetime

Capture immutable stage object namespace view and selected typed staged heads under the same existing publication/namespace cut, following captureLook's lock order. No arbitrary callback while native locks are held. Pin exact typed generation readers and base snapshot views before later body/metadata verification. If a generation disappears or its commitment changes during acquisition, retry the complete cut or refuse; never silently substitute the new head. Keep stage record lock only for needed acquisition/lifetime, not write-freezing the entire remote body verification. Return distinct local exact staged-input identity and portable logical result, plus role mapping.

Large sparse volumes should scale with verified nonzero data and metadata, not virtual size. Dense volumes need bounded batched read windows; file tree hardlink content reuse already exists as a separately qualified independent idea and must not be silently combined before consolidation. Measure cold, warm, large fragmented and dense controls; verify full-byte SHA on bounded fixtures and exact independent range/body samples on enormous sparse geometry. Geometry/notes/metadata/allocated-zero controls must cause expected equal or unequal decisions, not just optimize favorable replicas.

## Individual next qualification

- 1768 tests actual independent native target/staged volumes and trees, local Prepared divergence, semantic receipts, metadata and allocation distinction, and large sparse logical size.
- After positive results, compare batched sparse data reads to exact per-block reference under real dense and highly fragmented native roots. Preserve exact receipt bytes and actual data verification.
- Only then consider same-lineage extension of #359 (exact native input of that patch, not an unrelated aggregate). Explicit typed role semantics, immutable mixed object/typed cut, matching across independent stores, target/base and stage drift, unaligned/zero/hole/metadata change, native CheckRoot and stale local commit refusal. No shared Prepared, no distributed commit, no change to local authority or remote access.

Cross-server durable decisions and coherent view availability are separate from this portable intent shape; 1737 actual mixed-cut native reference and 1762 local state model cover that direction. DF228–231 future prompts cover broader distributed metadata/placement; do not duplicate their implementation here.
