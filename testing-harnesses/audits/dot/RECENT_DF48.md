# Exact DF48 audit overlay
- [Closed DF48 project commit](https://github.com/insightlabs38-pixel/zeros3/commit/3ab035dd3ea4498716bac3b1bdce51359120dfa5), raw zeros3.go SHA-256 2c18b77d45148dcc95ff3a7a5575c85df0c8bb224b739b3a9a48f72df64cc87d.
- [MA338](MA338/README.md) selected SHA-256 bd098fc8efca1c376505d4d3f4f2e80b94747f8a9a19e680fbe4488a0a27347c. Apply its joined aggregate patch to raw DF48, or its transition patch to the exact MA337 audit selection from DF47. Do not apply both. See [patch provenance](MA338/MERGE.md).
- [DF47 predecessor and selected chain](RECENT_DF47.md) · [DF48 audit journal](indexes/DF48_JOURNAL.tsv). No LR184 wire-preview code is enabled anywhere in the engine.

- MA339 extends MA338 with an exact no-op mark-memo forget check, sparse physical read ordering scratch and serial accounting. Raw selected SHA-256 fdd3343cf895fdfdbc84262599bf24793fa29b2517ce6bf9e08ae16c11b92402. Apply [MA339](MA339/patches/selected.patch) after MA338. Revalidation rotation and preexisting cache purge are unchanged.

- MA341 removes the redundant verified UUID membership map independently of the packed-digest membership table. Raw selected SHA-256 08b70e5440901e688942ffa7be937bffde2421b3550bc805308a9beee5d00138. Apply [MA341](MA341/patches/selected.patch) after MA339.

- MA342 replaces UUID-keyed transient representation memo membership with exact existing per-scan ordinals. Raw selected SHA-256 90bc53918320c770ae26aba128cd3d2ec5b0de2b6924cae837122e3ee212c75d. Apply [MA342](MA342/patches/selected.patch) after MA341.

- MA343 streams retained namespace history directly into final reachability steps when no placement observer is attached. Raw selected SHA-256 5cbf0d9792abcea7b37ac9f0982f2f48b6abf8fb9c62eece3302ee50ba8eacb3. Apply [MA343](MA343/patches/selected.patch) after MA342.

- MA344 keeps exact seen flags together and allocates representation pointers only after a positive closure. Raw selected SHA-256 5912042e68b3c92e91ccd3535fd81c483f7fc8e947170f7343b73dba502f35c4. Apply [MA344](MA344/patches/selected.patch) after MA343.

- MA346 uses a live-driven pack census only for sparse marks against one immutable resident locator level. All dense/on-disk/retired-level scans retain the original walk. Raw selected SHA-256 9f6c64693ff908ba72097321f39653479ce530b4f651ecdf59186945b723cbf8. Apply [MA346](MA346/patches/selected.patch) after MA344.

- MA347 replaces duplicate pack-index key copies with temporary exact ordinals into the already allocated decoded entries. Raw selected SHA-256 b899da7acb337417b36169aab6742d2a77974dda9d7d6cea64c5c34260f837a0. Apply [MA347](MA347/patches/selected.patch) after MA346.

- MA348 verifies full buffered slabs with one serial CRC update while parsing rows in the original order. Raw selected SHA-256 1893773d977f5b3d6c954278a04eaf476b27fe6d330dd5a92f8791af34221c70. Apply [MA348](MA348/patches/selected.patch) after MA347.

- MA350 uses spare ordinal bits as a tag filter; full digest equality is still required. Raw selected SHA-256 815098cc0fd0312950d45ce03ec629c0d39c7a16e58e957495e08af69086a447. Apply [MA350](MA350/patches/selected.patch) after MA348.

- MA351 removes a duplicate explicit metadata reread only for private finalized raw stages with an implicit index. Raw selected SHA-256 8895279fdaf4d87aee6f4948236991a852afd8092586cca5d5ce8a9665016522. Apply [MA351](MA351/patches/selected.patch) after MA350.

- MA352 sizes scratch to the largest actual verified run and preserves existing file order without sorting a second vector. Raw selected SHA-256 dbf9fc0984c7763406924c68fb66da0f2429da1717e679bb252f402e99c83f99. Apply [MA352](MA352/patches/selected.patch) after MA351.

- MA354 decodes ranges straight from their immutable checked block table; it still validates the full table and verifies each decoded block. Raw selected SHA-256 166bb5003b0d14942fb2c7499caed376ac6a7efe93bf4f209345fef452e5008c. Apply [MA354](MA354/patches/selected.patch) after MA352.

- MA355 retains compact start offsets into the verified remote read index and charges the array in the LRU. Raw selected SHA-256 2ef4f6a03dfc63853859fd6bac4d0dcdff7e25318ab2ee62d200a8920b43173a. Apply [MA355](MA355/patches/selected.patch) after MA354; use its DF23 test migration when running the repository suite.

- MA356 skips unused partial index geometry on whole remote records, but keeps partial/fallback behavior. Raw selected SHA-256 1f8ddd905ff332a281cd3b6067759afdbe93d1e145364b7291577207cdd00daa. Apply [MA356](MA356/patches/selected.patch) after MA355. The offline reconstruction script includes this patch.

- MA362 avoids the duplicate whole read on manifest-span fallback. Raw selected SHA-256 ea96a5ca7a41182fc1a6cb9fc9a630659312f90cde981d39fb6520f6bcdfe9fe. Apply [MA362](MA362/patches/selected.patch) after MA356. The offline reconstruction script includes this patch.

- MA360 shares concurrent cold reads of the same exact stub index. Raw selected SHA-256 57d784bb867824a77ba11dcc0eb0e520acb0e56f0d4b5cfd10fae4094dd9e004. Apply [MA360](MA360/patches/selected.patch) after MA362.

- MA366 checks reused bundle manifests by exact streaming comparison against their already-verified incoming bytes. Raw selected SHA-256 a87f9b7f4263e93297e5aeec74f59b7df2bf733f2925423a9bcdb2b179e82cdc. Apply [MA366](MA366/patches/selected.patch) after MA360.

- MA368 reuses bounded scratch for verified manifest frames while reading full and delta bundles. Raw selected SHA-256 80ff4a077382992bacc4a83600ca22c2c30167127591966eb8b92d44b26fd43c. Apply [MA368](MA368/patches/selected.patch) after MA366.

- MA367 verifies reused bundle chunks with the existing proof-only reader rather than allocating discarded decoded data. Raw selected SHA-256 e61faed766880d6eded7fe3a555f9c80032df54a6cecc87c4d1c9857534e0a7f. Apply [MA367](MA367/patches/selected.patch) after MA368.

- MA370 aliases the exact verified base inventory when a changes-only delta has identical manifest refs. Raw selected SHA-256 22c77951995e3f88559e03ef126fb10e21bc9c7f2b7626468f3106b28ba92b3c. Apply [MA370](MA370/patches/selected.patch) after MA367.

- MA372 avoids repeated snapshot frame copies and re-decoding for identical flat bundle retries. Raw selected SHA-256 d04290129efad648e1681e22a8b89e3bde46ed467e6d4aee5c754a783129964f. Apply [MA372](MA372/patches/selected.patch) after MA370.

- MA377 bounds canonical portable descriptor encoding scratch for large sparse changes-only deltas. Raw selected SHA-256 47c43dbdc15b81daa087d5fea9f314416873f639c1c64095faf55f0bd08b841f. Apply [MA377](MA377/patches/selected.patch) after MA372.

- MA378 validates paged snapshot identity without allocating the unused portable copy for logical readers. Raw selected SHA-256 c696b747272c7f4407ff71660d11f132f21b4ba7621a28b2d89ec878e31eaa9d. Apply [MA378](MA378/patches/selected.patch) after MA377.

- MA379 compares then validates exact portable paged bundle retries without a second materialized frame. Raw selected SHA-256 d6e8e93c57237025bfffd1a8ff2cd44c01084b966e38c88c2f307301ca8f4291. Apply [MA379](MA379/patches/selected.patch) after MA378.

- MA382 bounds encoding scratch in synchronous metadata page writers without changing page bytes. Raw selected SHA-256 bfd298f89f861a4cceae489c3b4c49c9cb70b9a0bde18fda537238f80c38a809. Apply [MA382](MA382/patches/selected.patch) after MA379.

- Apply MA392 exact ranked cache admission, MA394 indexed report-only annotation, and MA395 regenerated producer identities together in that order. Combined SHA-256 0297d9f08304f28eca52398beae9fe8c427b6489ea05f8d673072172c727e1e7. The one-time producer-specific cold-cache cost is recorded in [MA395](MA395/README.md).

MA403/MA404/MA405 compose in order, followed by MA411 producer regeneration. See MA407 for native complete-graph comparisons and LR207 for an unselected incremental postings alternative.

MA409 and MA410 preserve the canonical staging and pricing invariants; reconstruct their exact composition from the selected chain.

MA413 and MA414 are ZIP-only canonical read and write optimizations with no archive format changes. LR209 and LR211 are experimental restart approaches, separate from the chain.

MA415 reads only the unread suffix of a growing grouped-authority file; the original full verification and compaction still rescan.

MA419–MA422 compose the exact symbol metadata, restart and normalized executable read optimizations on MA415. No executable representation version changes; independently repeat producer checks when porting.

- MA428 seeks the already checked immutable DEFLATE translation frame grid without altering verification or frame reads. Apply [MA428](MA428/patches/selected.patch) after MA422. Exact source SHA-256 dd32639bab7f00c16c3a5a742a3846043159b02feb089d9ed3249b80618f7332.
- MA429 reuses the verified representation member binding on warm translation reads, with full accounting for the cached map. Apply [MA429](MA429/patches/selected.patch) after MA428. Exact source SHA-256 4fc46c3ef5a5aea12ef788484c5eb443885b71d0a56064e694c165bba894a017.

- MA434 passes the validated structured recipe to native Parquet/SST decoding instead of parsing it again. Apply [MA434](MA434/patches/selected.patch) after MA429. Exact source SHA-256 8da8626bae2e9661e7e1327a59b7eac52a6d5316f37e951eb7cf36c79d741507.
- MA435 reuses the checked component size during structured verification. Apply [MA435](MA435/patches/selected.patch) after MA434. Exact source SHA-256 0ea9bbe35d8b4efb059a4be10ed854f12c2d66dcfc66b649f08cf700d83643ea.

- MA436 uses partial-range Parquet replay state only for touched columns on a wide parsed directory. Apply [MA436](MA436/patches/selected.patch) after MA435. Exact source SHA-256 b491deb3b64db02af2280761b4bface8aa0e698f8307e03e8497b9a93f8b90b8.
- MA437 advances physical and logical SST prefix positions in one allocation-free walk. Apply [MA437](MA437/patches/selected.patch) after MA436. Exact source SHA-256 37925a5833b8f6285d0e44075fc07d83997502fefca843ab009dd3ecf6212526.

- Selected MA433 maps canonical translation components by validated member ordinal. Apply [MA433](MA433/patches/selected.patch) after MA437. Exact source SHA-256 33436420f6de8dc0553391f6c4a30ea7871c0412d62ea262895eddc3ebf6521c.
- Selected MA438 relies on existing duplicate-size proof only for the exact immutable verified cached object; other objects retain the explicit check. Apply [MA438](MA438/patches/selected.patch) after MA433. Exact source SHA-256 229105db93e62e24c2b069c8231af167fb33575138a02b670ba0db3bce5875e9.

- MA440 reads canonical SST digests from the existing member table instead of transcoding the wire suffix. Apply [MA440](MA440/patches/selected.patch) after MA438. Exact source SHA-256 bea48339d9da09f63552b57be1491cea1a5d3f36620dc76f047e674d1fb71050.
- MA441 does the same for canonical Parquet and keeps the noncanonical raw wire fallback. Apply [MA441](MA441/patches/selected.patch) after MA440. Exact source SHA-256 65e48cbf38e101138fc35f958fc4fd71db60cf4abfb2cc18a87a84a4890289cb.

- MA444 packs authenticated all-raw translation frame state into a smaller shared-cache entry while retaining raw bits and frame verification. Apply [MA444](MA444/patches/selected.patch) after MA441. Exact source SHA-256 111f33f2b55b0af6f305f028edbd86fda1503ef9924ca9087b8dc0882b954a2f.

- MA443 defers bitpatch source scratch until a frame can perform a COPY rather than checking at every COPY. Apply [MA443](MA443/patches/selected.patch) after MA444. Exact source SHA-256 9533bb5467cae557dfe4ab7eb0808c2e18f9ddcf2dc865f964789cb4212b8d54.
