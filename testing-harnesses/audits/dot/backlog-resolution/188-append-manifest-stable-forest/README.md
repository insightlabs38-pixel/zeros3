# 188: Immutable binary forest for native append manifest stable prefixes

Independent DF143 actual native manifest workload, follow-through to flat reference pages unit180. Flat page roots still grow with number of pages. Use a binary forest of immutable sealed chunk-reference pages and explicit mutable tail pages. Read the actual verified native append continuation's stable prefix count; only full pages below that count are eligible for sealing, since the rest can merge/change on a future append. Binary carry merges same-height sealed nodes, each branch linking exact child digest, row count and aggregate logical bytes. Root contains ordered forest links plus exact native metadata; internal logical lengths permit hierarchical seeking in a possible native implementation. The reference reconstructs every row by independently parsing root, branch and leaf bytes, verifying every content hash, logical aggregate and row count. No new production format, SHA substitution, liveness or persistent-state change.

Native source and ELF 1/8/32/128MiB objects plus 128 small append pieces, repeat genuine corpus bytes for larger object sizes, all native manifests read by exact stored SHA and original current continuation. Eight actual native series, exact reopened whole bodies and native deep verification. Page widths 16/64/128 reference cost; count only new immutable nodes plus each root; one captured prefix root at append64 remains modeled live alongside current. Best observed write-width is 16 in all eight panels; below is logical bytes, not physical CAS/index/repack cost or native snapshot-format qualification.

| Family | MiB | Native writes | Forest writes | Reduction | Two-root retained reduction | Max path depth |
|---|---:|---:|---:|---:|---:|---:|
|CLDR|1|88,425|107,046|−21.1%|−51.0%|1|
|CLDR|8|238,869|114,346|52.1%|2.4%|2|
|CLDR|32|1,066,062|133,189|87.5%|34.5%|4|
|CLDR|128|4,713,798|175,556|96.3%|40.9%|6|
|ELF|1|123,453|106,936|13.4%|−40.4%|1|
|ELF|8|507,897|116,189|77.1%|21.3%|3|
|ELF|32|1,985,142|136,690|93.1%|37.5%|5|
|ELF|128|7,640,706|187,047|97.6%|42.5%|7|

Compare 180 flat-page best at128MiB: CLDR416,122→forest175,556 bytes, ELF452,359→187,047. Forest spends a little more retained metadata (CLDR43,440 vs flat41,069; ELF67,877 vs flat63,411) and additional seek traversal, but reduces repeated root-list rewrite. Small inline manifests remain better, so adaptive representation is appropriate if native qualification supports it.

A possible native design must explicitly bind stable prefix semantics and page geometry to immutable manifest identity and verify exact canonical object bytes with existing SHA. Reuse only proven immutable reference pages, including crash recovery and when append's previous state is reconstructed rather than cached. Native page DAG retention must count nodes for all exact roots and bundle/peer/authority consumers. Measure actual metadata physical bytes, page-read depth and warm/cold range costs; compare hierarchical and flat for intermediate sizes. [IPFS UnixFS CID profiles](https://specs.ipfs.tech/ipips/ipip-0499/) and [HYDRAstor retention DAG](https://www.usenix.org/legacy/event/fast09/tech/full_papers/dubnicki/dubnicki_html/index.html) are related precedents, not native qualification. Held promising; actual format implementation a substantive later individual investigation. No cumulative work.
