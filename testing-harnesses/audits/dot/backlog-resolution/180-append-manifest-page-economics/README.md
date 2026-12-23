# 180: Exact append manifest pages as a storage architecture lead

Independent DF143 study of its known repeated complete manifest writes. Current append never rewrites stable chunks but serializes all chunk references on every append. Compare a self-contained reference codec that stores content-addressed immutable chunk-reference pages over the actual ordered references from native verified manifests. Root holds every digest, page logical byte count, exact metadata, original total row count and selected page width; each leaf contains 32-byte digest and fixed 4-byte length. Independent parser checks root metadata, reference order, page hash, all row lengths and page logical byte totals. Exact object hash, ETag, metadata and append identity are unchanged in the model. Native production format remains unchanged.

Actual native append series: initial 1/8/32/64/128MiB objects, 128 variable small appends, CLDR/CRD source and independently generated ZeroS3 ELF (repeat authentic input for objects larger than each file). Native readManifestSHA supplies the actual encoded current manifest bytes and decoded rows on every step. Page widths 16/64/128/256; account new pages relative to previous root plus a single modeled preserved prefix at append64, and charge complete new root each time. Retained logical bytes include both current and held root, all unique reachable reference pages. All ten native cases (129 exact manifests each) complete exact reopened whole object and deep verification. This is logical metadata codec economics, not native physical write-I/O or a real snapshot-backed new format.

Best of four page widths in each workload (bytes compared against actual current encoded manifests):

| Family | Initial MiB | Width | Native manifest writes | Reference writes | Write reduction | Two-root retained reduction |
|---|---:|---:|---:|---:|---:|---:|
|CLDR|1|16|88,425|108,654|−22.9%|−52.9%|
|CLDR|8|16|238,869|121,439|49.2%|1.0%|
|CLDR|32|16|1,066,062|187,059|82.5%|33.6%|
|CLDR|64|16|2,055,954|260,442|87.3%|36.5%|
|CLDR|128|64|4,713,798|416,122|91.2%|44.1%|
|ELF|1|16|123,453|108,842|11.8%|−42.0%|
|ELF|8|16|507,897|134,392|73.5%|20.2%|
|ELF|32|16|1,985,142|251,763|87.3%|36.6%|
|ELF|64|64|3,878,778|312,117|92.0%|42.7%|
|ELF|128|64|7,640,706|452,359|94.1%|46.3%|

The result establishes a strong scaling signal, including a clear small-root counterexample. A qualified adaptive representation would keep small inline manifests, select paged references at a measured threshold, and use a hierarchical index (rather than a growing flat page directory) for much larger objects. Must retain exact content and metadata identities, immutable page hashes, random-range seeking, root publication atomicity, bundles/exchange and authority-reader compatibility, and full live-graph retention for every page. Compare actual persistent bytes including CAS/pack/index/GC overhead and crash cuts before any new format, not just this logical codec.

Relevant precedents: [HYDRAstor (FAST 2009)](https://www.usenix.org/legacy/event/fast09/tech/full_papers/dubnicki/dubnicki_html/index.html) uses immutable content-addressed DAGs rooted by retention. [IPFS UnixFS layout](https://docs.ipfs.tech/concepts/file-systems/) and [IPIP-0499](https://specs.ipfs.tech/ipips/ipip-0499/) distinguish balanced and append-oriented shapes, with explicit canonicalization profiles and layout-dependent identities. ZeroS3 must preserve its existing exact SHA and object/manifest identities rather than conflate DAG identity with object data hash.

Held for a substantive new native format rather than accepted as a speculative patch. Test code and per-width observations retained; no cumulative.
