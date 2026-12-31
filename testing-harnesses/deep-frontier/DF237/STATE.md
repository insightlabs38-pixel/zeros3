# DF237 state

- Status: **DF237_READY**. Contributor slot 2 of group DF236-DF239; DF239 integrates, qualifies and publishes. Report: README.md.
- Owner token: df237-da69fd012dd3. Lease RELEASED 2026-12-31T20:41:06Z; renewal stopped. Handoff from the original session at abaebb0e.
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
- Candidate: commit 1cb3755fd5d68773dc03607ead345ff630aad252; zeros3.go d5071013192ab9910afffe451693b5318ac1b0b0, zeros3_df237_test.go
  deaaaf7cf053554ab2be9e020ca1afd85e7bd329, zeros3_df237_lab_test.go a632886c44095957f26a3b4a4ab6842ab0654fe2 (tag df237lab), testdata/fuzz/FuzzDF237Import.
  The commits after it change only this directory. zeros3_iv_dev.go spliced into zeros3.go as section 16zj10 and deleted.
- Also changed: docs ZEROS3_PROTOCOL (Interval collections), OPERATIONS, ARCHITECTURE, STATUS; testing-harnesses/z4/c1/srcmap.py row 16zj10.
- Focused tests: raw/tests.txt (7 DF237 tests in both modes, race, fuzz, 3 hook tests). Lab: raw/lab.jsonl (906 regions, all exact).
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: source map (toc_check fails until
  then), producer sums (TestDF45ProducerIdentity fails until then), test costs (timings in raw/tests.txt).
- Interfaces: README.md, "For DF239". Remaining obligations: none.

## Handoff (2026-12-31, checkpoint before READY; kept for history, all steps done)

- Finished: interval collections in zeros3_iv_dev.go (section 16zj10, still a separate file: splice it into zeros3.go before section 16zk
  and delete the file); hooks already in zeros3.go (route, discovery `intervals`, ownerOps and ownAdmit cases, `zeros3 intervals` dispatch).
  Import (BED, GFF/GTF, VCF, tsv), changes (add inline or add_from, remove lines, remove regions, header), region query, export (exact
  input bytes), show, verify (digests, order, page cuts), diff, owner routes, CLI. Tests in zeros3_df237_test.go, all passing on 76aa5da7:
  TestDF237{Model,Service,Refused,Lasting,Race}, FuzzDF237Import (180 s, 246k runs, PASS; one found input kept in testdata/fuzz).
- Half-done: lab zeros3_df237_lab_test.go (tag df237lab) and code/{tabix_remote.py,parquet_model.py,verify.py}; never run to the end
  (first run stopped on a verify.py bug, fixed in this checkpoint, not rerun). No raw/ receipts yet. srcmap.py row, docs (PROTOCOL,
  OPERATIONS, ARCHITECTURE, STATUS), README.md and IDEAS.md not written. Timing receipts of the focused tests not recorded.
- Lab data (public, AWS open data; put in their own empty directory, e.g. /tmp/df237data):
  curl -o hg38.genes.gtf https://ngi-igenomes.s3.amazonaws.com/igenomes/Homo_sapiens/UCSC/hg38/Annotation/Genes/genes.gtf (151,467,494 B,
  sha256 d3519b58...a949abb); same path with genes.bed (sha256 05ff36fc...25d9ff4); the VCF slice by pysam over
  https://1000genomes.s3.amazonaws.com/release/20130502/ALL.wgs.phase3_shapeit2_mvncall_integrated_v5b.20130502.sites.vcf.gz,
  TabixFile(u).header then fetch('22',16000000,21000000), one line each with "\n" (130,411 records, sha256 ef77477a...d9cf); pip install pysam duckdb pyarrow.
- Next steps: (1) DF237_DATA=DIR DF237_OUT=testing-harnesses/deep-frontier/DF237/raw DF237_SETS=bed:hg38.genes.bed,gff:hg38.genes.gtf,vcf:1kg.chr22.16-21M.sites.vcf
  go test -tags df237lab -run TestDF237Lab -timeout 2h . ; fix what it finds (it checks native = tabix = DuckDB line for line and verify.py's root);
  (2) splice zeros3_iv_dev.go into zeros3.go, add the srcmap.py row ("// 16zj10. Interval collections" after 16zj9), gofmt;
  (3) rerun the focused tests (normal mode; -race on TestDF237Race) and record names, times and source hashes in raw/tests.txt;
  (4) docs and README/IDEAS; (5) DF237_READY with pin, candidate hashes, lease released. Do not run validate.sh (DF239 does).
- 2026-12-31T20:08:11Z: handoff taken by the continuing DF237 thread (original session stopped after abaebb0e); same token kept.
