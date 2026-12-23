# F49-I2: persistent exact chunk-list pages for frequent retained append manifests

**Held architecture experiment, not a native-format integration.** Owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e`, engine blob `09f279f0e8ef237400e423185b922abaf96ff9e2`.

Native ZMF2 manifest bytes contain 36-byte rows for each chunk and a complete chunk-list digest. Appending one row rewrites the entire flat vector. The prototype separates immutable row pages (32, 128 or 512 rows) and a 32-way authenticated tree of child digests, row counts and logical sizes, producing COW updates only along the rightmost path. A new descriptor retains the precise native flat header, original chunk-list digest, full logical manifest digest and new page root digest. Every complete expand must reproduce **every native ZMF2 byte**, not just the chunk order. Retained snapshots expand after subsequent changes and must not change. Partial route traversal validates the root and each visited page; a future native schema must bind that paged root in its namespace. It does not claim to verify the original flat digest without expanding all rows.

## Actual corpus and experiments

Use 4,000 lines from real LogHub HDFS/Apache files and 4,096 held-out lines from real BGL/Hadoop/Zookeeper logs, preserving each line's exact bytes. Every line or group of 16 lines is one commit, with one native-valid chunk reference per line; this models a small append geometry before possible tail coalescing and is not a claim that the currently held F49 native append implementation actually produces these rows. Object SHA-256/MD5 are maintained over actual content, native binary manifest creation records total length, UUID, metadata and exact rows. Every commit is expanded and byte-compared to the actual native `encodeBinaryManifest` output. Every 16th committed root is kept as a historical snapshot (plus the last). Physically publish each sampled flat manifest as a native static pack record and the complete deduplicated retained page/descriptor closure in the same native pack geometry. Include actual pack header/index/record overhead. Measure committed COW bytes separately from discarded intermediate pages for multi-line batches; no credit for pretending intermediate uncommitted roots must have been published.

First and extended 12 native panels passed; all full byte checks, retained roots and authenticated partial route assertions pass.

| Corpus / append batch | Leaf size | Flat metadata written | Committed paged bytes | Retained native flat pack | Retained native paged pack |
|---|---:|---:|---:|---:|---:|
| Dev, 1 line | 32 | 289,015,873 | 6,264,338 | 16,113,533 | 485,969 |
| Dev, 1 line | 128 | 289,015,873 | 12,878,537 | 16,113,533 | 820,994 |
| Dev, 1 line | 512 | 289,015,873 | 38,137,864 | 16,113,533 | 2,129,975 |
| Dev, 16 lines | 32 | 18,130,993 | 459,033 | 1,104,773 | 155,362 |
| Dev, 16 lines | 128 | 18,130,993 | 872,472 | 1,104,773 | 140,843 |
| Held, 1 line | 32 | 303,030,145 | 6,471,405 | 19,026,153 | 526,963 |
| Held, 1 line | 128 | 303,030,145 | 13,317,811 | 19,026,153 | 938,305 |
| Held, 16 lines | 32 | 19,008,505 | 473,589 | 1,258,320 | 176,334 |
| Held, 16 lines | 128 | 19,008,505 | 901,557 | 1,258,320 | 165,752 |

Single-line 32-row COW reduces projected metadata write bytes by 97.8–97.9%; actual retained-history packed bytes fall 97.0–97.2%. At batch16, the 128-row retained pack is smaller than 32-row despite greater publication bytes: the final page passes between sampled roots and fits packing better. A single final root with no retained history has a slightly larger closure than a native flat record (at held 4096 rows: native 147,692 B; 32-row closure 153,061 B and 134 objects, 128-row 149,149 B and 34 objects, 512-row 148,117 B and 10 objects). This is not a universal space win for ordinary append-free files. Journal frames, stored data components and namespace structures are not included in these metadata-only prices; F49's permanent journal cost remains separate.

The implementation computes the incumbent native flat manifest in the research harness on every commit to establish exact reconstruction. A real paged format which retains the original logical chunk-list and flat-manifest SHA encodes must still account for sequential full-row hashing, or introduce an explicit authenticated page-root identity with compatible transitions. The reported COW byte counts are not a claim of O(log n) total CPU, nor do the actual native pack prices prove a live publication protocol.

## Matched partial metadata geometry

A third pass fixes the original route sample order to commit chronology, rather than sorting by layout-dependent root digest. Thus all page geometries now search the same five retained versions and same 1,360 byte offsets per cohort, including several exact chunk boundaries. Each page route verifies the root hash, every selected page digest/dimensions, and exact native row and byte start. Full flat digest is separately verified by complete expansion.

For dev single-line commits, total cold metadata bytes over the 1,360 lookups are 98,397,360 if fetching the entire original flat manifest every time, versus 3,139,894 / 6,353,842 / 20,519,904 for 32/128/512-row leaves. Held single-line counterpart: 100,747,440 flat versus 3,159,008 / 6,412,128 / 20,848,800. The smaller leaf is a substantial cold metadata advantage. Warm immutable distinct page totals are roughly 348–374 KB across the five snapshots, close to just caching each native flat metadata blob once (the dev flat once total is ~362 KB); no claim of an order-of-magnitude warm benefit. Branch/page dependency fetches, per-page physical cost and request locality need native runtime qualification.

This justifies further architecture work on high-commit-count retained histories. A production solution needs feature negotiation, atomic root publication, exact page ownership/reachability and GC, import/export and old-reader transitions, manifest identity semantics and physical recovery cuts. A more measured leaf-size policy should choose smaller leaves for frequent small commits and larger for ordinary current-only roots. No default wire or native engine change.

Reproduce with Go 1.27.0, pinned DF135 source, the test file in code, and ZEROS3_MANIFEST95_ROOT pointing to the LogHub corpus (exact input digests in raw; original provenance unit059). Run TestBacklogManifest95. Initial flat/page experiment, layout-dependent first route diagnostic and corrected matched chronological panel all preserved; all focused panels passed.
