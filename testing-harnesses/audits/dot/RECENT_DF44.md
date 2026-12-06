# Reuse the selected DF44 audit patches
The audit branch root is historical. Work in a detached checkout of closed DF44 f59a37a6a703ecfe893fb522540d822336de658b, reconstruct the earlier base according to [MA126/METHOD.md](MA126/METHOD.md), and apply the selected patches in order. Check each source SHA-256 before applying the next patch. Alternatives in neighboring directories are independent controls, not additions to this chain.

| Order | Selected patch | Resulting zeros3.go SHA-256 |
|---|---|---|
| MA126 | [fixed tables and exact size-only price](MA126/patches/selected.patch) | a277087c0358fc3839d0298ec1e34f891bd32f59d5bf18cf8a970acb0802f190 |
| MA127 | [lazy flate and compact prepared tables](MA127/patches/selected.patch) | 4d2ec55054703f2f58b81ca3a648e476da65b8d60f97cb5a650fa4067563767a |
| MA128 | [bounded pack verification workspace](MA128/patches/selected.patch) | 25d308c262eef9d2114fb7ce84a6d441d0b5bab667d397fb0838e53a4c144c3f |
| MA129 | [single opened verification handle](MA129/patches/selected.patch) | 657bec275910942b54ea49148aac449b32fd328610b626f10263adcb4ad03ebe |
| MA130 | [reuse retry comparison scratch](MA130/patches/selected.patch) | 2b435dfb42096cc6ab52ac9bcc04f91fa0d14d7ff2f6b0b816cfd33d8fad8975 |
| MA131 | [exact range header fast paths](MA131/patches/selected.patch) | 20139671f81d99bf69179f3dadf2b871f674111436aab7787b9b7aea086e6d83 |
| MA132 | [reuse disk-write scratch and build exact cache names](MA132/patches/selected.patch) | 8459bc02528baaf685b3d30ad24b2ff6a925c27ad7f03beabe55cfa3cb69dd12 |
| MA135 | [exact persistent cache invalidation](MA135/patches/selected.patch) | bed3aae4d06ef828a7e61e188dd21eb0a0d3c030eb4f622ec994eb67fa402ed9 |
| MA136 | [lazy asynchronous pack writer](MA136/patches/selected.patch) | 5e10c31a32900fd9a606ccc280bf65ab4dfb9cf6f810b68c09324b82cf03657d |
| MA137 | [elastic bounded pack writer buffers](MA137/patches/selected.patch) | 9bca9fdc6a23cc945863bee0b6d84d4251ff7c7c4483487ff489ac3cad505927 |
| MA139 | [release logical source bytes after stage encoding](MA139/patches/selected.patch) | 8bb5f6ce63dfe293ef13cd05474c2cf1597a2c2ebc1a0658856372c10b4bef1f |
| MA140 | [smaller windows in existing adaptive maintenance](MA140/patches/selected.patch) | b6ece14806f4285509554761d3cff3afc4bf99eea1cd47c735f3fc01c7440d9e |
| MA141 | [stable pack planning with explicit array ownership](MA141/patches/selected.patch) | 37215057f621d7331aff03b48d7a0ec342e46033e7670db0d2575c671f8dd4a2 |
| MA142 | [reuse destination proof handles and bound loose hashing](MA142/patches/selected.patch) | 3e14af0b135f62636a2aa6f15c63a756ad97d4077c8e6586cf8b264510fd9b11 |
| MA143 | [reuse packed source stage readers](MA143/patches/selected.patch) | f9f6ead8d3c447286cf9ff51705f0819ae1751cf6081ffbe8d84d8f645bcbfc3 |
| MA144 | [guarded bounded destination proof scratch](MA144/patches/selected.patch) | 6e58b4f5d550a700da16c3196b185f6f761e19e457f00b8a154ffdd599f51049 |
| MA145 | [discard-only general CAS proof](MA145/patches/selected.patch) | 88aedfa39e2d54d1e6ba0446bd34b182e8cebb00860ac4f6502f7b47dc891dbd |
| MA146 | [isolated cold proof read windows](MA146/patches/selected.patch) | b02f15e95a2988e92c8dd416ec5839b147537d475092ffbe5a11f2ce3c625b50 |
| MA147 | [shared block-local upper-tail proof](MA147/patches/selected.patch) | 771d719ec59582c33b63ddcb1830da994f8c3a8160f4534075d5cc966cac5353 |
| MA148 | [allocation-free remote span geometry](MA148/patches/selected.patch) | 9744ba6631059827b48fe4dc5076bd65fe01780f5e7a2ffa0ecd6de63e98736b |
| MA149 | [exact linked verified-index recency](MA149/patches/selected.patch) | a9fccd8339de8f450b4db9b3030016fb419d2888a604ceb97e1c0d64adb9dc15 |
| MA150 | [bounded wire assembly and dictionary-aware sidecar proof](MA150/patches/selected.patch) | b9fa854701fcbcefe23d3c898893d3535f5d684a39e1efa31f8955f1931f874c |
| MA151 | [private staged-file verification workspace for recall](MA151/patches/selected.patch) | 945e12c9aa2ed32f4769860812965e202c887b49ac232d7c06fdc9a939baec8f |
| LR91 | [bounded serial 256 KiB recall reads](LR91/patches/selected.patch) | 04d08af02ebf4f717ed990fb7240c1f6e13a5c44f842297822f147bd682646b6 |
| MA152 | [reuse validated pack directory for cold recode planning](MA152/patches/selected.patch) | 56266bd7406e1395cdff76cc208225b42bfa52cff4cb2cb3865ab5769d5f218f |
| MA154 | [skip provably doomed native codec setup](MA154/patches/selected.patch) | 5ca732d02ed1015542b337981442616199cad55e9367847854547866f0332475 |

[LR77](LR77/README.md), [LR78](LR78/README.md), [LR79](LR79/README.md), [LR80](LR80/README.md), and [LR81](LR81/README.md) preserve prototypes and negative cases. They do not change this selected chain. MA129's integrated keep gate and MA130's combined cache-fill variant are intentionally not selected. Use each batch's test receipt and scope; this chain has not been qualified as an upstream merge.

[LR82](LR82/README.md), [LR83](LR83/README.md), and [LR84](LR84/README.md) extend the forward research record; none changes the preferred chain. [MA138](MA138/README.md) is a qualified resident-credit alternative, not an additional patch in this chain. [MA139](MA139/README.md) selects only the logical-lifetime patch; no metadata-array/mailbox variant is replayed in the preferred series.

- **MA155** exact dictionary-trial allocation reuse. Apply MA155/patches/selected.patch
  after MA154. Cumulative SHA-256: ed7ab304d0b50e18436ce15da5cdfc642f9e9b12fd774cb80dc80949330ef779.

- **LR93** exact narrow COVER frequency on wide tables. Apply LR93/patches/selected.patch after MA155. Cumulative SHA-256: 3ce6d5e06301776079b270eb4d535357a46f13f3bf56212ff8867b89f33fcf85.

- **MA157** share verified cold dictionary work within one snapshot. Apply MA157/patches/selected.patch after LR93. Cumulative SHA-256: 180f30ace64e1e4c36b94f4fee6da9fe7ebeb9a81523c0e848aef1ee480f8c90.

- **MA158** preserve zero heap allocation on warm verified dictionary hits. Apply MA158/patches/selected.patch after MA157. Cumulative SHA-256: 636742b5159f166d0b3490cc98ac2d782c22b992f910b1ea0fa0e60e4ab149d8.

- **MA159** one-pass namespace-generation read proof and bounded page jobs. Apply MA159/patches/selected.patch after MA158. Cumulative SHA-256: e8f8f0eef940357e6f33e7c1211a0ae694d05f1554e27419eb57c1e444c70b62.

- **MA160** bound journal witness scratch to actual uncovered bytes. Apply MA160/patches/selected.patch after MA159. Cumulative SHA-256: 359bf85514f352f9c7dd0b88ac2e4b682864f59a15f86f7ed4596ada8287dffb.

- **MA161** aggregate exact bucket runs within each validated page. Apply MA161/patches/selected.patch after MA160. Cumulative SHA-256: 086c09c5649e16dca380d9fd71ec85b79707d8f4965c589f8efe3aa063f30bea.

- **MA162** exact timestamp projection, bounded LIST pack handle reuse and XML preallocation. Apply MA162/patches/selected.patch after MA161. Cumulative SHA-256: 50b33eff9e8f3cd2efc050165d8e3273af909b6ea644c125c4ec125b56aa3b2d.

- **MA163** verified LIST locality windows, preserved logical error order. Apply MA163/patches/selected.patch after MA162. Cumulative SHA-256: c679fce201e09f4f0069facd1e5af5c6c6055e3781c43474377f60e8c0e25e33.

- **MA164** bounded integer part selection and flat active-upload shortlist. Apply MA164/patches/selected.patch after MA163. Cumulative SHA-256: 8b2561840db6282451d2bac806585c013eb0eabc2d0e02fd4a2a97b805ce767c.

- **MA165** owned packed-record scratch in multipart fallback and explicit validation mode. Apply MA165/patches/selected.patch after MA164. Cumulative SHA-256: 9b6538480da257853a41da2b1d2e23496fb307b82ed96879ada2cf2a91bae540.

- **MA166** bounded owned loose multipart read, bypass scratch for at most one chunk in a single part. Apply MA166/patches/selected.patch after MA165. Cumulative SHA-256: 4153db675288bf65623cd1e8b4cfb459598377afa8ea55c52f2c6ea1ec095a3e.

- **MA167** bounded verified recipe decode and scratch in J2 replay. Apply MA167/patches/selected.patch after MA166. Cumulative SHA-256: 92c9f45b630c678add6e57e3969e13e957c1bd0afa95066a192e8763c8c5deba.

- **MA171** one verified bundle source decode and bounded exact repetition folding. Apply MA171/patches/selected.patch after MA167. Cumulative SHA-256: 0d844c04e43c2636914e085300e951b233a49d41d573d19c198261f1a09522c8. MA168, MA169 and MA170 remain independent previews.

- **MA172** private bounded returned-byte workspace for exact thin bundle base proofs. Apply MA172/patches/selected.patch after MA171. Cumulative SHA-256: 68d8f48863d16f59c81ccce6ee55fadc6a66c4c8819e4ff66c0c3db582649fcb.

- **MA176** guarded verified signed flat snapshot summaries, no paged or maintenance change. Apply MA176/patches/selected.patch after MA172. Cumulative SHA-256: 6ac792a39350ad267c4da4f31698628e816e6fa304cb5b8ed5a138d9e382a192. MA173–MA175 remain independent bundle previews/labs.

- **MA177** request-owned verified page parsing and exact leaf encoding for signed paged snapshot summaries. Apply MA177/patches/selected.patch after MA176. Cumulative SHA-256: b1abc170cc85399d581c1c1fcfc0cf30cdafc334e3437341098ecb355115222d.

- **MA178** exact portable proof without an unused second frame, and owned comparison scratch for paged creation. Apply MA178/patches/selected.patch after MA177. Cumulative SHA-256: dc1f33205c6e06a131db5864e2fcd7146f48178f834c95ae71aa62b27acca06d.

- **MA182** return all owned upload pipeline buffers after worker shutdown, including aborts. Apply MA182/patches/selected.patch after MA178. Cumulative SHA-256: 1d69b3bed7ce42821874f2556f6b66f2b06baf9f9a701285d4e2010e0c648b7b. MA179–MA181 are independent previews/artifacts.

- **MA183** retain already verified local multipart span proof during pipelined recuts, with exact storage presence fallback. Apply MA183/patches/selected.patch after MA182. Cumulative SHA-256: 1c255adc5b7d98f1a2290678d95ac9ff77aefb68b24d231d2507ff4bcbc5fe99.

- **MA184** lease upload pipeline buffers on demand, preserving the six-buffer hard cap. Apply MA184/patches/selected.patch after MA183. Cumulative SHA-256: 29e2aeec3e830c4dbb4bee23c9a28479d935baa651644ba8235188dfc19c73bf.

- **MA186** move small verified raw views into unused decoded capacity in mixed pipelined runs; no extra allocation. Apply MA186/patches/selected.patch directly after MA184. Cumulative SHA-256: 07bd10a14bc9f2b5bc24af76f3bdd672a10a56d3963b7e16c7c5a166b1fc77c5. MA185 stays an independent preview.

- **MA187** coalesce bounded adjacent identical packed range references using one verified CAS chunk. Apply MA187/patches/selected.patch after MA186. Cumulative SHA-256: cc7f7fb3c80591f436d33c6ee750ea7033bc3eaa911d6ae00de4de2ca9470c7f.

- **MA188** allocate 8 KiB pack-index scan scratch for small packs, retaining the original 256 KiB behavior for larger indexes. Apply MA188/patches/selected.patch after MA187. Cumulative SHA-256: 99a599714c65fef386a45d6754e141a3f26bbbafd6e3d52390176a0727e0ddf4.

- **MA189** use short shifts in tiny locator buckets and two extra partition bits only in the measured medium-size window. Apply MA189/patches/bounded-sort.patch after MA188. Cumulative SHA-256: 8c1cea83e1d1353b6cad27ea7dad79ebdcddbfcbf2b4ab6a295dbc36e858882e. Duplicate census stays an independent prototype.

- **MA190** size primary and fallback rows exactly when the immutable sorted locator has many repeated digests. Apply MA190/patches/selected.patch after MA189. Cumulative SHA-256: 2ed205c7cf9f4fa07d79e3d4cf9eb8a0d8b2f083221c936cbe43731febe64d19.

- **MA191** retain the durable prefix digest for local seal retries; assemble the native pack tail in one allocation. Apply MA191/patches/selected.patch after MA190. Cumulative SHA-256: a6294a9f85ec17756de1736c75bf58bd82f6d3bb632feeaa3b44458a9b614c7b.

- **MA192** compare every raw pack metadata byte with fixed read-back scratch, borrowing the existing seal index or regenerating blocks for other writers. Apply MA192/patches/selected.patch after MA191. Cumulative SHA-256: 7323ad09f4e2377a6e5c9db86a5f2fecff98fb4230a681269d85d1e376338977.

- **MA193** validate the exact raw pack ledger on one descriptor using a bounded-probe row table and the full validator on mismatch. Apply MA193/patches/selected.patch after MA192. Cumulative SHA-256: fb8be2309f4e88cbabd8af727b0c756aa8486c9d190a60d841218158c42d9fa8.

- **MA194** size the segment write buffer and hard rotation by exact admitted raw records after the unchanged presence/dedup checks. Apply MA194/patches/selected.patch after MA193. Cumulative SHA-256: cef074bd5793b1fa217806b9106cfe3532fe10c318b5f237e66446a150438cbd.

- **MA197** use a branchless exact lower-bound count within short persisted fingerprint buckets, falling back to binary search at 13 entries. Apply MA197/patches/selected.patch after MA194. Cumulative SHA-256: 3fe29d8818ff62e40729603e8a0e4f486bd196931c6b78bf7d55e108f23bf934.

- **MA198** stream CRC-checked locator run metadata through one bounded reader buffer and validate bounds before indexing, preserving the native format. Apply MA198/patches/selected.patch after MA197. Cumulative SHA-256: dc8c10b98662ac508a887e0967930973cae16e809bf22e0083fc7d4bbe535633.

- **MA199** borrow sequential locator row bytes from each run cursor's reader, avoiding a per-digest heap scratch allocation without changing row validation. Apply MA199/patches/selected.patch after MA198. Cumulative SHA-256: 62858b23bca32342d6e7b24491f6ebffd1b74854e52d67d8e1dd86d8fac9259e.

- **MA200** reserve remote speculative bytes only for pages newly owned under the cache lock, and skip unaffordable ranges without suppressing later affordable work. Apply MA200/patches/selected.patch after MA199. Cumulative SHA-256: 87cfc4b7e320b9fe9fda9292f9e96610e7c51c1040ab08e008920fd673d13eee.

- **MA201** reuse an unsuccessful full-page disk cache read buffer within one fill; successful pages transfer their backing ownership and cannot alias later misses. Apply MA201/patches/selected.patch after MA200. Cumulative SHA-256: a589323b7298452b5dababbda0f4afb4a23e2209d04b1cd56eca797514267f60.

- **MA202** reserve pending persistent-cache writes against current allocated blocks; sample physical receipts and keep invalidated blocks charged until freed. Apply MA202/patches/selected.patch after MA201. Cumulative SHA-256: 3fd6d15c4013885cd3d73dcf3aa50c0c0e6494e9979e7be989ba9e9ea0b0a84f.

- **MA203** run a single contiguous native remote GET directly, borrow consecutive page-pointer views, and retain parallel dispatch for multiple GETs. Apply MA203/patches/selected.patch after MA202. Cumulative SHA-256: f8955b492fbe4d7307f752c71b1248751080064a5dfbd9e0d3c3ce89295ce0a7.
