# Exact DF47 audit overlays

- Closed project commit: 7c4bd2447118b2b93a13da7f05a547a4d17e5515.
- Raw project zeros3.go SHA-256: 470f6612c0fcc1ef38f19cd246567481fe62288344d4965e71a424d1b7947e10.
- MA288 selected reconciled audit SHA-256: 19baf36cd93989ae4025d8afaa05af2588d1368ad2dfced52b10ab16b78e6786. Start from the raw project engine, then join all nine MA288 patch pieces in natural lexical order, verify the joined digest and apply it. See [MA288](MA288/README.md) and [the DF46 predecessor trail](RECENT_DF46.md).
- This overlay includes the selected chain through MA286. No LR168 cohort-proof or LR169 sparse-extent prototype is enabled. Trace individual patches in the older journal; do not apply them again on top of the joined patch.

- MA290 extends MA288 with a same-descriptor index and exact output proof for keep-unchanged, plus private reusable scratch. Selected SHA-256: 056eca6048f46eaacbec04efc35e5ae85310d7cea865296cc5414a0e07bdade0. Apply [MA290](MA290/patches/selected.patch) after MA288. No cross-command provenance reuse.

- MA291 extends MA290 by marking repeated exact context words once across ordered proof work rather than once per occurrence. Selected SHA-256: 17d62665c87747549ef25e0625206d1cdc0f159ba59a39c7a4792a4919833744. Apply [MA291](MA291/patches/selected.patch) next. All DF47 live-coverage and context retention rules remain.

- MA293 extends MA291 by replacing per-bucket slices with inline head indexes and a single lazy additional-position array. Selected SHA-256: 5063cfbdbcec9dba437e017824f5cd2326f178df6e334fcb588b80eddfcaeb61. Apply [MA293](MA293/patches/selected.patch) after MA291. Decoder, full-byte string/evidence comparisons and stored formats remain.

- MA295 extends MA293 with bounded streaming LIST decode and unchanged full-page/read-versus-parser error ordering. Selected SHA-256: efba7b51ec9b7faac2969ae282263191299658f2ac51350f1d5998c1944ea0f5. Apply [MA295](MA295/patches/selected.patch) after MA293.

- MA296 extends MA295 with a private scratch-only per-page scan visitor; callers still commit counts or delete only after complete enumeration. Selected SHA-256: 2437f6fe4c4af0fa127c5fdbd07dbffa8f799b6502a2cce57d9e621a34d46b86. Apply [MA296](MA296/patches/selected.patch) next.

- MA298 extends MA296 with the single cached page demand lane; original multi-page read and protocol untouched. Selected SHA-256: 9e6e387ce59352316e68bb33f07026c007cb9489a2459ee88b1413a66c5cc927. Apply [MA298](MA298/patches/selected.patch) after MA296.

- MA300 extends MA298 with one reused binary ETag scratch and one final owned string in multipart assembly. Selected SHA-256: 10dda2d5ddaed502b6ce1455fcefaca7294b739dc6b7636ec9f6e62ec38637d4. Apply [MA300](MA300/patches/selected.patch) after MA298. Wire ETag predicate unchanged.

- MA303: fixed ListParts response wire assembly; raw patch output bb50142568fd933920cb4107309293597f35a3d338545d58d2cbb707bead5ad5.

- MA304: fixed-schema ListObjectsV2 XML with rune-safe escapes; raw patch output 45f1fc204c400b7c0aa796a0c8261c1aba7968424dc144f8b790c9e9986ea612.

- MA306: time-only metadata preflight followed by fixed ListObjectsV2 wire rendering, [apply after MA304](MA306/patches/selected.patch); raw 034819f2c410dbee7e485faf9e515eff47ca91b65ef6fd6ffe0170563cad1a73.

- MA307: ordered candidate snapshot during large registered disk eviction bursts, [apply after MA306](MA307/patches/selected.patch); raw 596442493f41b2bbb5f75cf73bff3b4d679da117a4ad7a9053a656b7cc611b0a.

- MA308: cursor over one directory snapshot per untracked eviction burst, [apply after MA307](MA308/patches/selected.patch); raw 501348cdf8066cb3670bdea01c2b04a512a22ffc4998aebab77f0535d11b0efb.

- MA313: native LZRC direct-distance state locals (branch retained), [apply after MA308](MA313/patches/selected.patch); raw e8a981fc1e68c6324ddc4e607abb10552a435ec7d039bbc88a99f46e458bc598.

- MA321: borrow and release local sync CDC views, [apply after MA313](MA321/patches/selected.patch); raw fae1544182e34b4fcb186709836271eaf55d7b5843e6eef4a14a2e2821b370bc.

- MA320: exact LZRC scheduled price snapshots, [apply after MA321](MA320/patches/selected.patch); raw 0a5a4d028bfb704398059af1a1c214651f43105a234febd4f405d1b40a0a05a5.

- MA322: single sync plan map with explicit relay offset discard, [apply after MA320](MA322/patches/selected.patch); raw ba010be617a9d7c255a49778053e1af24e1d5fb8e6df27d7b8a498f07d834f3f.

- MA323: skip empty sync transfer queues and bound sparse v1 reservation, [apply after MA322](MA323/patches/selected.patch); raw db23e529809bddab2563d7bbe4584acd71f9b13bae19941f8a256623d87630f4.

- MA327: reuse local payload SHA after exact digest verification, [apply after MA323](MA327/patches/selected.patch); raw 13f48a67a6ee88f85431d7feacfe98c7da4b24705a96678134ed1e7a60c8d962.

- MA328: pool local sync read bytes only after HTTP body close, [apply after MA327](MA328/patches/selected.patch); raw dc1a7103f8238e685c5e6cb096649053142d29251c5b7e872b045f1f68e61ccd.

- MA329 extends MA328 with direct immutable relay descriptors for ordered output, occurrence accounting and commit, keeping first-occurrence negotiation rows separate. Selected SHA-256: e086fe9ddd2155ae21de4d8dcdf08d0d39fd80fa5620e217145f04d1cbf27539. Apply [MA329](MA329/patches/selected.patch) after MA328. Apply the test-accessor patch only when rebuilding the associated test tree.

- MA330 extends MA329 with exact no-work replication planning after positive requested equivalence and after empty missing-set proof. Selected SHA-256: 88079eff84c51c4960ceacc5d57d5161b9d845844989f85d0888c0edfd820dc6. Apply [MA330](MA330/patches/selected.patch) after MA329.

- MA331 extends MA330 with an additive identity-only projection for v1 single-object destination lookups. Selected SHA-256: a1e38ecbf9b39003a996c9f16028f77d7048b2c53e52d9ba1998bcbc538fd89d. Apply [MA331](MA331/patches/selected.patch) after MA330. Exists/ETag/identity and manifest verification remain unchanged.

- MA332 extends MA331 by serving current non-closure descriptors from their existing verified compact manifest. Selected SHA-256: 116c4c1ff7a7f0f45772529a3b515144d28931f7af0eea299346683c6ade8db4. Apply [MA332](MA332/patches/selected.patch) after MA331. Retained versions and closure keep the previous path.

- MA333 extends MA332 with explicitly acknowledged destination-only v3 native batch identity. Selected SHA-256: 0440acc96dae0b662a2cbe6051722797e9ae1506153fc5d40245a2483bc483f7. Apply [MA333](MA333/patches/selected.patch) after MA332. Old unacknowledged replies and all source rows retain full validation.

- MA334 extends MA333 with private owned JSON capture and scalar-only totals for equivalently skipped native descriptors. Selected SHA-256: fb290f0754e38dc97a3ca5cba852b3c20ed1a897d498a858dd08bad3cb9c837a. Apply [MA334](MA334/patches/selected.patch) after MA333. Do not apply the capture-only comparator to the selected chain.

- MA335 extends MA334 with bounded native batch envelope assembly for large owned canonical item JSON. Selected SHA-256: 535e16a923dd05215d5ac52866d85b218cf406f1088af64c213c8e5c28a5524f. Apply [MA335](MA335/patches/selected.patch) after MA334. Unowned, small and unexpected bodies use stock JSON.

- MA336 extends MA335 with a bounded allocation hint for large incoming full sync descriptors. Selected SHA-256: 864fb4be1977c7fdc7cf70ac6a5f4bffd134faaa2f547997077b83f0b2fdd849. Apply [MA336](MA336/patches/selected.patch) after MA335. Exact Go JSON decode and all protocol/length checks still run.

- MA337 extends MA336 with reusable prevalidated lowercase digest spellings. Selected SHA-256: 287fc8f536064721f1ebe63f7a6905558dc2d5a16dbfc05222e2b570d7387a53. Apply [MA337](MA337/patches/selected.patch) after MA336. Preserve the original mixed/uppercase conversion and all invalid-digest/length failures.
