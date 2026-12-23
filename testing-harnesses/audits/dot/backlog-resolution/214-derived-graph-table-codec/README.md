# 214: exact compact codec for derived live-graph core tables

**Held research for D49-I5, no persisted graph authority.** Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Existing native live graph is derived process memory and intentionally rebuilt after restart. This reference measures only core live digest/count/length/UUID/aux/tier tables, not the entire capture, UUID maps, snapshots, external dependencies or lifecycle. Nothing feeds a recovered table to GC, deletion or a native mark. Source graph is checked against the independent full native oracle before measurement.

Actual native 2048/8192-object stores with both unique small values and shared real CLDR source chunks (1024 distinct repeated 4KiB bodies). Freeze the live entries, sort by full digest, encode exact fixed rows vs prefix+varints vs separate column streams. All variants carry full SHA-256 of encoded bytes and exact reconstruction of every active table count/length/digest/ID/aux/tier field. DEFLATE-6 envelope lossless comparison, exact graph scan proof. All 24 table cases pass; no new on-disk or trust contract.

At 8192 roots:

| Family/table | Native table bytes | Fixed encoded | Compact encoded | Column encoded | DEFLATE column |
|---|---:|---:|---:|---:|---:|
| unique chunks | 442368 | 360483 | 278340 | 278563 | 263905 |
| unique manifests | 655360 | 557091 | 474944 | 475171 | 427908 |
| shared chunks | 72960 | 45091 | 36115 | 35875 | 33356 |
| shared manifests | 655360 | 557091 | 474930 | 475171 | 388506 |

Unique 8192 graph whole estimated heap1.425MB vs core column wire0.754MB, compressed0.692MB; shared graph1.056MB vs core0.511MB compressed0.422MB. The gap includes other graph state not represented by the codec and is not a complete-checkpoint savings claim. Core encoding ~2–3ms per large table; exact in-memory index rebuild ~0.48–0.77ms each. Actual logical journal SHA ~1ms at8192 and full independent native oracle ~76–87ms, with the central observation that a journal fingerprint alone cannot validate snapshot, authority, physical records or current disk truth. Mandatory complete proof remains the expensive term.

Potential is quick reconstruction of a derived planning/read-only cache with a valid capture and explicit authority boundary. A full checkpoint still needs exact snapshot/namespace/authority/source/physical lifecycle and verification before any destructive work, including after unexpected restart. Avoid interpreting this partial codec as a persisted GC authority. [FAST16 failure-consistent deduplication](https://www.usenix.org/system/files/conference/fast16/fast16-papers-chen-zhuan.pdf) motivates conservative reference accounting; [FAST25 GogetaFS](https://www.usenix.org/system/files/fast25-pan.pdf) motivates pricing duplicated index maintenance rather than skipping safety.

Reproduce with exact stock engine and included graph helpers and reference codec, ordinary TestBacklogGraph214TableCodec, CLDR corpus via ZEROS3_LZRC131_ROOT. All source roots and reconstructed core tables verified exactly. No native persisted cache or replay change.
