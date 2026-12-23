# 192: Incremental immutable manifest forest reference codec

Independent DF143, substantive follow-through to 188. Instead of rebuilding all pages in the reference model and counting dedup hits, implement a path-copy continuation API using only the verified previous root's sealed frontier and supplied mutable suffix. Root parser verifies exact encoded root digest, width, metadata size, bounded row/byte aggregates, decreasing sealed frontier levels and bounded tail geometry. Each node load verifies its content address, exact leaf row/size or branch child-count/length equations and level. Append takes the actual native continuation's stable prefix, confirms unchanged previously sealed rows in the test, constructs only newly sealed or tail pages and binary carry branches. Prior sealed references are carried from the previous decoded root, not arbitrary new metadata assertions. Independent full row traversal and seek by exact logical byte counts; model GC marks current plus explicitly held prefix and discards only unreachable reference-map nodes. No native storage paths or deletion changed.

Four actual native append series at 8/128MiB, real CLDR/CRD and ELF, 128 variable appended pieces, authentic corpus repetition for large objects. Every step exact native readManifestSHA, every reference root re-parsed and all ordered rows reconstructed; 16 independently chosen byte seeks per step compared to actual native manifest rows and inner offset. Held prefix at step64 remains exact despite modeled GC, final native object reopened and fully compared/deep verified.

| Family / MiB | Native rows re-encoded | Incremental rows encoded | Native manifest writes | Reference new nodes + root writes |
|---|---:|---:|---:|---:|
|CLDR 8|6,345|2,249|238,869|119,284|
|CLDR 128|130,645|3,669|4,713,798|187,960|
|ELF 8|13,818|3,578|507,897|124,117|
|ELF 128|211,948|4,028|7,640,706|199,286|

At 128MiB actual row-processing count falls 97.2%/98.1% and modeled encoded bytes -96.0%/-97.4%; reference codec's fixed child-link overhead slightly higher than 188's minimalist variable format. This directly demonstrates incremental work rather than just deduplicated output bytes. No wall comparison asserted because exhaustive validation and modeled GC are intentionally outside an optimized native publication path. Four exact native series pass. Code is reusable independent reference, not production format, and no native accepted change. Next step requires exact root/manifest identity compatibility, source prefix lifetime proof, actual reader/graph/bundle integration and real durability/physical qualification. No cumulative work.
