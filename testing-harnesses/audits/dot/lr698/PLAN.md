# LR698: When is a second local pass for a verified offload worth eliminating?

Hypothesis: the current offload can reuse a physical read of verifiably immutable local bytes for more than one calculation. Distinguish read calls, bytes supplied by local files, actual cold I/O, hashing work, and origin traffic; those are different costs. MA2231 is the instrument-only census before any attempt to fuse the paths.

## Keep these invariants

- Require the same pack identity and footer proofs, the same raw-record/block checks, and exactly the same serialized read index and/or whole-read fallback.
- The real remote object still gets size-checked and read back for a complete verified digest before any replacement local stub is published. No proof is reused across different object byte streams or store identities.
- Input changes or a failed read continue to fail closed. Any safe batched precomputation is scoped to its immutable pack/object publication and must bound retained bytes.

## Candidate after the census

Retain the existing small metadata/layout pass. Measure a single ordered local pass feeding both the whole-object name hasher and per-pack verification, while using those same bytes when deriving index body data and table fragments. The per-object and per-pack hashes are both still calculated; this is a potential reduction in byte rereads, not a shortcut for the cryptographic checks. Upload still requires its normal body read. Do not retain an entire variable-size bundle; start with a bounded reader window and explicitly fall back when metadata working sets are large.

## Acceptance gates

Use current reproducible raw, DEFLATE and cold LZRC packs, actual dictionaries, distinct object alignments, cold as well as warm storage, and remote round-trip publication with exact stub/index hashes. Compare to independently measured phase census and a no-fusion control. Select only if local read reduction survives the working-set bound and lower allocator/CPU cost does not come from bypassing a verified path. If end-to-end is origin-bound, keep the experiment and qualified small builder changes instead of rewriting publication.

## Transfer from current literature

- [Gupta et al., FAST '26](https://www.usenix.org/conference/fast26/presentation/gupta) carries integrity metadata along the existing I/O path without requiring the same checks to be discarded. ZeroS3 should test the analogous use of a local byte stream, not require FS-PI, a particular kernel, or a change to its application-level proof.
- [Zhang et al., FAST '26, SkySync](https://www.usenix.org/conference/fast26/presentation/zhang-zhihao) reuses storage metadata for compatible sync checksums. This motivates checking digest provenance and scope; it does not make a finalized SHA-256 digest composable into a bundle digest or eliminate end-to-end verification.

## First concrete variant from MA2231

The bounded singleton is simpler than changing streaming bundle publication. Its object key is already determined by the pack ID. For an eligible pack that ordinary PUT already buffers, use one bounded read to fill that same upload buffer; check its identity and derive its read index from that exact byte slice. Send the same bytes, keep only the resulting index/hash after PUT, and still require independent remote HEAD and full byte-stream digest before publishing the stub. Bundles and larger or multipart uploads keep the existing path. MA2235 compares that prototype with stock and uses mixed bundled fixtures as a fallback control.
