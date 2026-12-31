# DF237: interval collections, annotations and variant calls read by region

Contributor slot 2 of DF236-DF239; DF239 integrates and runs the gates. Pin research/next b811b52a (DF232-DF235). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, Go 1.27.5; htslib by pysam 0.24.1, DuckDB, pyarrow. One run per figure, no A/A: timings are descriptive only.

## What was missing (cost map on the pin)
No root knew coordinates. A region of an annotation or variant file was a GET of the whole object (hg38 genes.gtf: 151.5 MB, 1,065,949
lines) or, by htslib, ranges of a bgzip copy and tabix index kept beside it as two more objects, both rewritten by any change. Tables
(DF212/213) prune row groups by min/max begin, which long features defeat; streams order by offset; DF236 owns ordered records.
Weighed: (a) genomic intervals (tabix rules, standard tools to qualify against); (b) graph adjacency (no standard store format or tool;
edge tables fit DF212/213); (c) spatial tiles/GeoParquet (bbox statistics already in DF212/213, Zarr in DF217). Selected (a).

## What was built (zeros3.go section 16zj10, `zeros3 intervals`, /_zeros3/v1/intervals; no new feature, root kind or record)
A collection is a file tree generation: `intervals.json` (layout, contigs, header, trailer, pages, items) and `data/SHA256` items: the
imported file by reference and files of added lines. Pages end where a line's FNV-1a hash says (or at a contig end, 8,192 records, 1 MiB),
each with contig, first/last begin, largest end, SHA-256 and its runs of items. Queries read only pages whose first begin < end and largest
end > begin, then check each line by tabix's rules (BED, GFF3/GTF, VCF with END as htslib reads it, tsv). Changes add lines (inline or by
reference), remove lines exactly or by region, replace the header; they rewrite the pages they touch and the following ones until a cut meets
an old one. The root is a function of the exported bytes: a changed generation has the root of a fresh import of its own export, which an
independent program (code/verify.py) recomputes. Export, show, verify, diff, owner routes, CLI. Retention, captures, archives, transfer are the tree's.
Fixed here: a late error in a streamed export was appended to a 200 answer; it now breaks the answer off (TestDF237ExportBreaksOff).

## Lab (raw/lab.jsonl; zeros3_df237_lab_test.go; code/tabix_remote.py, parquet_model.py, verify.py)
iGenomes hg38 genes.bed (8.66 MB) and genes.gtf (151.5 MB), 1000 Genomes phase 3 sites chr22:16-21 Mb (19.7 MB, 130,411 records).
302 regions per set (100 each of 1 kb, 100 kb, 10 Mb, contigs by records; 2 absent). Native: one signed GET per region to the server.
**Every one of 906 answers equals tabix's (cold and warm) and DuckDB's over Parquet, line for line; verify.py's root equals the store's.**

| set | added alloc: collection / bgzip+tbi | p50 ms 1 kb / 10 Mb: native, tabix cold, tabix warm, DuckDB 8k rows | bytes read, 302 regions: native pages / Parquet row groups 8k, 128k |
|---|---|---|---|
| BED | 98 KB / 2.6 MB | 0.44/0.38, 3.8/3.9, 0.44/0.57, 1.4/2.6 | 33 MB / 160 MB, 846 MB |
| GTF | 582 KB / 8.7 MB | 0.55/1.84, 13.1/15.2, 0.08/2.2, 2.8/3.9 | 82 MB / 81 MB, 573 MB |
| VCF | 82 KB / 3.1 MB | 0.13/0.38, 1.2/2.4, 0.002/0.9, 0.8/1.9 | 400 MB / 94 MB, 203 MB |

Parquet bytes are zstd-compressed column bytes of the row groups that statistics keep (a local file); native bytes are uncompressed pages.
A release (0.5% removed, 0.5% moved 3 bases, 0.2% new, spread over the file): the collection's generation adds 172 KB / 2.0 MB / 250 KB
(BED/GTF/VCF; 160/2,114/248 of 382/2,583/299 pages rewritten, 0.05/0.88/0.12 s); a new object version adds 8.7 / 151.4 / 19.5 MB, a new
bgzip+tbi 2.6 / 8.7 / 3.1 MB. Import of the GTF: 0.73 s after a 0.20 s PUT; the head is 0.35% of it, 0.62% after the release.

## Negatives and limits (measured)
- The collection keeps the text as the store keeps objects: here uncompressed (151.6 MB allocated for the GTF against 8.2 MB of bgzip).
  It adds 0.4% to an object already there; it is not smaller than bgzip+tabix for a file kept only for region reads.
- Warm htslib (one reader, decoded blocks cached client side) beats a server round trip for small regions; cold htslib (index fetched per
  reader) is 6-24x slower. The VCF's 10 Mb regions over a 5 Mb slice return 3.9 MB each on average: native reads 400 MB of pages, Parquet 94 MB.
- Export of the GTF 0.59 s against 0.19 s for a GET of the object (pages read and checked one by one).
- The head is rewritten whole each generation, and runs fragment (529 KB -> 937 KB). Dropping generation 1 frees nothing while any page
  names the imported file; no compaction. Server bytes for htslib count what the server wrote before htslib closed ranges it left open.
- Not done: unsorted input, compressed input, GFF3's ##FASTA, BAM/CRAM, a tabix index of an export, refget names of contigs.
- Identity (the DF prompt's caution from 28,800 namespace round trips and 10,390 view comparisons): records are lines; equal lines are
  equal records, removed once per line given; a contig is the name the file uses. Dense traversal costs the pages a region spans.

## For DF239
Seam: owner routes beside 16zj7's (ownerOps, ownAdmit), discovery `intervals: 1`, route in the server's dispatch, `zeros3 intervals`.
Regenerate: source map (srcmap.py row added), producer sums, test costs (raw/tests.txt). No interaction with DF236/DF238 code found.
