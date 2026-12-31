# DF237 state

- Status: active. Contributor slot 2 of group DF236-DF239; DF239 integrates, qualifies and publishes.
- Owner token: df237-da69fd012dd3. Lease claimed 2026-12-27T16:29:26Z, expires 2026-12-31T22:04:57Z (renewed before expiry).
- Baseline pin: research/next b811b52aa4a26b1c205571c9ff08f15621f937ce (DF232_COMPLETE DF233_COMPLETE DF234_COMPLETE DF235_COMPLETE
  DF232_DF233_DF234_DF235_INTEGRATED, all leases released; FF from 7db1c913). Gates (DF235 raw/gate.txt): fast PASS 569 s, authority PASS 2325 s on 7151b02b.
- Predecessor slot DF233: COMPLETE, READY d8903dc9 and released, published at the pin. No recovery needed.
- Cost map (pin): no root knows intervals. A region read of an annotation or variant file is a GET of the whole object (hg38 genes.gtf from
  iGenomes: 151.5 MB, 1,065,949 lines) or a bgzip+tabix pair kept beside it (8.17 MB + 557 KB index) read by ranges; any change rewrites both.
  Tables (DF212/213) prune row groups by min/max, which long features defeat; streams order by offset; corpora (DF218) by sample; DF236 owns ordered records.
- Compared: (a) genomic interval collections (BED, GFF/GTF, VCF; tabix's coordinate rules); (b) versioned graph adjacency (no standard
  storage format or tool to qualify against, edge tables fit DF212/213); (c) spatial tiles/GeoParquet (DF212/213 keep GeoParquet and bbox
  stats, DF217 holds Zarr). Selected (a).
- Selected scope (section 16zj10, `zeros3 intervals`, /_zeros3/v1/intervals): a collection is a file tree generation: intervals.json (contigs,
  content-defined pages of records with first start, max end and SHA-256, each page a list of byte runs of items) and data/ items (the input
  file by reference, files of added lines). Region queries read only candidate pages on the server; changes rewrite only touched pages;
  export gives the input bytes exactly. Invariant: a query returns exactly the lines tabix returns for the exported file; the root is a
  function of the exported content, so an incremental generation equals a fresh import of its own export.
- Seam for DF239: owner routes beside 16zj7 packages; trees, so archives, retention, captures and transfer are those of 16za.
- 2026-12-31: resumed own interrupted work (all four sessions stopped 2026-12-27 ~17:19Z); same token, branch unchanged since 76aa5da7.
