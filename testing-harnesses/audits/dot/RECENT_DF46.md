# DF46 forward audit baseline (isolated, not a development merge)

Closed upstream: `1c8e7a66fac81a253369c3d376e054fe6765d228` (DF46_PARTIAL).
Frozen ancestor: `04e574d75f2e31a0f1464b2a0b60e07f5e52aa6a` (closed DF45).
First restore selected MA221 as in [RECENT_DF45.md](RECENT_DF45.md).
Then compose it with the two upstream sources using [MA224](MA224/REPRODUCE.md).
Exact selected audit SHA-256: `55d839e3c4cb72c6dc1d4f134e5ced84f2516c42672f7eaf0ff1a38807cd9143`.

The DF45 ledger remains immutable for lineage. Future changes should
cite the exact current base and preserve the independent producer guard.

- **MA225** removes one intermediate JSON copy for portable frames while
  preserving all bytes and the paged digest-only path. Apply
  [selected.patch](MA225/patches/selected.patch) after MA224.
  Exact cumulative source SHA-256:
  `0341c4d2d7c6e0b806ea8f881cd89aa916db20adf838b869264249cb28c5a7da`.

- **MA226** bounds transient snapshot catalog frame-buffer growth with a
  same-fd allocation hint. No authority, EOF or stored bytes change.
  Apply [selected.patch](MA226/patches/selected.patch) after MA225.
  Exact cumulative source SHA-256:
  `88a1744cae3ea49d426101377a77da406b95649d202eec5db54da6d27dbceec0`.

Additional structured evidence for the DF46 interval lives in
[indexes/DF46_JOURNAL.tsv](indexes/DF46_JOURNAL.tsv) and the adjoining
DF46 coverage, findings, patches and research shards.

- **MA227** computes the equivalent portable proof for large paged
  publications without keeping a second payload buffer. Keeps stock
  below 8,192 entries. Apply [selected.patch](MA227/patches/selected.patch)
  after MA226. Exact cumulative SHA-256:
  `e942567b869dd8c1da4c660593841f67be33feb3a0b88d6d5473fb0382b7c4b8`.

- **MA229** borrows request-owned raw scratch on all authenticated
  page reads in the snapshot summary, without changing cache
  admission. Apply [selected.patch](MA229/patches/selected.patch)
  after MA227. Exact cumulative source SHA-256:
  `174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.

- **MA237** projects the verified page union for the ordinary
  snapshot-page sweep without retaining full descriptors. Apply
  [selected.patch](MA237/patches/selected.patch) after MA229.
  Exact cumulative SHA-256:
  `2130a8ab09f4b488e818475c1993d1d8b60d924be7630d78bbe0393c290301c5`.
  MA230–MA236 are previews, not required for this chain.

MA239 extends the exact MA237 overlay with one immutable string owner per canonical leaf fragment. Selected executable source SHA-256: `9d559786c0ee85c193796f42d32a27532a2631550597b73d3772ddd299e4938b`. No storage format change; apply [MA239](MA239/patches/selected.patch) after MA237.

MA242 extends the exact MA239 overlay to full paged snapshot reconstruction, combining request-local raw reads and immutable leaf text for catalogs with at least 1,024 rows. Selected SHA-256: `2559bc97cda5fbe1a2afc8f9d3ae18f2930a3fc7f2b579dbbbc5a12120b30077`. Apply [MA242](MA242/patches/selected.patch) after MA239. MA240 and MA241 are independent packed previews.

MA244 extends MA242 by allocating each decoded ZMP1 page key only once. Selected SHA-256: `6228af222c37b22b30d73f20a76037020af687aec30802a681f93c9e947aad18`. Apply [MA244](MA244/patches/selected.patch) after MA242. MA243 packing and LR155 key formats are independent previews.

MA246 extends MA244 with SHA/size-only identity preparation for descriptor-level object diff. Selected SHA-256: `9b90ef14c38658f0992cae9d7f27bb62cdd7c2a3a31b5f0aafac0c3c5b6bfb11`. Apply [MA246](MA246/patches/selected.patch) after MA244; MA245 is a negative control.

MA247 extends MA246 by removing a verbose-only lookup map from the default inspect summary. Selected SHA-256: `9ca51b414b4a170fda8bd094c8b7bfaca9c7b7af03557b3cac14fc4bc3fccd00`. Apply [MA247](MA247/patches/selected.patch) after MA246. LR156 sorting is an independent, unselected alternative.

MA248 extends MA247 by using reused exact per-prefix maps for large object diffs. Selected SHA-256: `a96d0c3d7cd3ca0cfcb73a7132ce8d6c5468cc8346ee2ed7be2fb2d75929d02e`. Apply [MA248](MA248/patches/selected.patch) after MA247. Keep the reference maps on small or concentrated inputs.

MA249 extends MA248 by treating sharing totals as unavailable when the signed descriptor and reachability responses both name known but different versions. Selected SHA-256: `69d4b3ac640df493398be7b353c1f67ab52f1fa1114c7f2ce6cf1e48a920016d`. Apply [MA249](MA249/patches/selected.patch) after MA248. It does not imply cross-root snapshot isolation.

MA250 extends MA249 by comparing parsed descriptors without extra temporary metadata sorts. Selected SHA-256: `aacaab9465b046df366caa028af80e958d5c99839c9d92a817691902e8d35ec1`. Apply [MA250](MA250/patches/selected.patch) after MA249. No authority, ETag, destination-precondition, or wire-format change.

MA251 extends MA250 by pinning the current, history, and multipart diagnostic root views together under the existing Store lock. Selected SHA-256: `645dc0e172ad7036c4a85787b947d13dba2b086e8cf7dd43e01129bb42375114`. Apply [MA251](MA251/patches/selected.patch) after MA250. Snapshot-file lifetime and capture remain separate.

MA252 extends MA251 with exact reread-verified manifest parse reuse limited to multi-snapshot diagnostic scans. Selected SHA-256: `07a02e3744092941709c82ac6d7e7488b8a4aec4b9969c5e0e817d497f1bcb0e`. Apply [MA252](MA252/patches/selected.patch) after MA251. MA253 and LR158 are independent unselected catalog investigations.

MA262 extends MA252 by decoding binary serving manifests directly into their owned digest and end arrays after the unchanged outer SHA check. Selected SHA-256: `109f96379773673517a4d7a452e0d8b57d19fe58f2deb7d31994903214d32612`. Apply [MA262](MA262/patches/selected.patch) after MA252; no MA260 proof preview or MA261 bundle preview in this chain. Canonical JSON retains its original fast path.

MA266 extends MA262 by preventing a post-purge manifest load from joining an old generation and by protecting a replacement flight from stale completion. Selected SHA-256: `dd0e4aebf8f18ddf910c3594370bedcbeca102439bc361cc3aae3f51a47e3edd`. Apply [MA266](MA266/patches/selected.patch) after MA262. MA263–MA265 are independent at this checkpoint.

MA263 extends MA266 with native wide binary serving indexes using modular 32-bit ends and one 64-bit absolute checkpoint per 128 rows. Selected SHA-256: `b26615e9b7cd5afd684bbc91b75380ed4899ecd8de219912d4124e89460f8779`. Apply [MA263](MA263/patches/selected.patch) after MA266. No JSON, wire, verification, or stored layout change.

MA267 extends MA263 with generation-separated compiled XD serving flights and no stale repopulation after purge. Selected SHA-256: `f5efd7ba87d621e5401277c72bd55460fc57697a038a58dd19cdec32758ee617`. Apply [MA267](MA267/patches/selected.patch) after MA263. No format or admission threshold change.

MA268 extends MA267 by skipping a chunk-cache clone when the reader's epoch is already stale. The original final locked check remains. Selected SHA-256: `44385001bd70d7305311ad7e9cd89aac3e19a88063eaef529d1e061d5110ac5d`. Apply [MA268](MA268/patches/selected.patch) after MA267.

MA269 extends MA268 by bounding legacy JSON chunk-lane allocation from the actual array and charging the retained capacity. Selected SHA-256: `57d03fda79888d8cbfab0207e1f5ef1bfff20d971331a3a34e8087fff993017c`. Apply [MA269](MA269/patches/selected.patch) after MA268. No wire, parsed semantics, or SHA changes.

MA271 extends MA269 with immediate no-handle CAS proof propagation only on a serving cache miss. Selected SHA-256: `3e3added4bdd1b4ae3d1246e78bb23923b9a53ebc8aef268720c4f9d78a0b576`. Apply [MA271](MA271/patches/selected.patch) after MA269. The separate MA260 diagnostic preview remains unselected; direct fallback still hashes.

MA273 extends MA271 by using the single freshly hashed chunk as the serial whole-object SHA only when actual EOF and an empty read buffer prove it is the full object. Selected SHA-256: `d1a68c6f0fd82ef53566ddc62531ba71a3033e40b1a3b00a15eb94b9cbce0c32`. Apply [MA273](MA273/patches/selected.patch) after MA271; the ingest pipeline and all other SHA paths are unchanged.

MA276 extends MA273 by reassociating the frozen Gear recurrence over four bytes without changing first-match ordering or returned state. Selected SHA-256: `7a814bf38b7d166fe128b638699cce9319b21a8a073cc3a70df36ec8e1b564e0`. Apply [MA276](MA276/patches/selected.patch) after MA273. All CDC boundaries and format identity remain unchanged.

MA281 extends MA276 by processing segment locator queries in bounded eight-record windows over borrowed digest pointers, holding the old accepted-byte and publication rules. Selected SHA-256: `83305bb7cc42ff0e1e3d17320d6071176224082ac4e7dd3e8ad949632fa3621b`. Apply [MA281](MA281/patches/selected.patch) after MA276. No physical or wire format change.

MA283 extends MA281 by removing raw-pack proof tail data and making the bundle verifier keep a bounded ring that only resolves the real trailer. Selected SHA-256: `56673736bd0ed4baf64d405095270cf62a965b1cc4e71f3f605e57e67609182a`. Apply [MA283](MA283/patches/selected.patch) after MA281. Length, full SHA-256, member equality and per-attempt reset remain mandatory.

MA284 extends MA283 by detecting strict offset ordering and using exact binary search for wide bundle trailers. Selected SHA-256: `dbb6e078e8333886f0d3aeb6f11def87433e40679c9e8d62624b79300840b5e4`. Apply [MA284](MA284/patches/selected.patch) after MA283. The original scan remains for narrow or unordered trailers.

MA285 extends MA284 by avoiding complete-row allocation and secondary path/digest temporaries in backup inventory parsing. Selected SHA-256: `5d563d8f795e3b9dc015b923088931732bc87c6f55ef6f2117a4b341abb49e9d`. Apply [MA285](MA285/patches/selected.patch) after MA284. The inventory still verifies and emits the same evidence.

MA286 extends MA285 by reusing one private copy buffer across each serial backup or restore walk. Selected SHA-256: `9d2f95c297e444f87f59cb5f3b7cc614bdf96370ff9bea401d21ea37b1e430db`. Apply [MA286](MA286/patches/selected.patch) after MA285. Logical SHA, sparse allocation, fsync and restore proof ordering are unchanged.
