# F39: compositional reconstruction and exact bitstream replay

Pin research/next b82b981af. Candidate `patches/f39-candidate.patch` (about 100 lines in zeros3.go plus one test file).
Verdict: adopt the patch. It cuts nested read work 2-25x on held-out data with exact bytes; hard-codec
(Brotli, LZ4) page replay has no cheap restart here, and the evidence for that is below.

## Paths measured (lab harness `code/zeros3_f39lab_test.go`, build tag f39lab, counters in `code/`)
Authentic nested histories forced through normal optimize, maintenance and compaction: nokogiri gems
(tar > gzip > tar > jars or ELF), Maven tar.gz and zip (gzip > splice > ZIP jars), virtualenv sdists, npm and
random controls, pyarrow Brotli and LZ4_RAW Parquet (generated edits on real text). Policies default and strong.

## Cost map (pin, dev, exploratory; `raw/reads.tsv`, `raw/profiles.txt`)
- gzip > splice > ZIP (d-mvn strong): a 4 KiB read costs 5 ms, 28 ms CPU and 110 MB allocated. 96% of the bytes
  are a fresh 4 MiB reconstruction ring per ZIP entry replay (about 25 entry replays per read), sized for 1 MiB
  units even when the entry is a few KiB.
- concat > gzip > concat (d-gemj default): no range route reaches a nested gzip, so every 4 KiB read rebuilds the
  whole 13 MB gem by DEFLATE re-encoding (339 ms, 0.7 s CPU). Nested gzip records no seek index (depth 1 only).
- Brotli pages (d-pq-br strong): a 4 KiB read re-encodes the whole page, 95-100 ms; LZ4_RAW pages 9 ms.
- Warm equals cold everywhere: nothing is reused across requests unless the opt-in window cache is on.

## Candidate (one patch, three parts)
1. Ring sized to the stream's plaintext in `repIRReconstructStream` (memory bound unchanged for large streams).
2. Concat ranges composed through each overlapped derived child's own range reader (gzip/zstd seek, splice,
   ZIP, nested concat, frames), root concat added to authority range reads; declines (old path) when any child
   has no range reader. Bounded by the existing decode work and depth limits.
3. gzip seek index recorded for nested containers too (the `seek` store feature already covers any depth).

## Held-out result (frozen in `FROZEN.md` before fetching; `raw/heldout-score.txt`; ABAB plus A/A, same host)
- H1 PASS, Tomcat 10.1.60-63 tar.gz strong: 4 KiB p50 28.3 to 11.8 ms, CPU/read 69 to 26 ms, 301 to 12 MB/read;
  serial 64 KiB 2.0x faster; whole object 1.79 to 0.93 s and 21.4 GB to 0.87 GB allocated per read.
- H2 NOT EXERCISED: default policy stored every held-out sqlite3 gem version as CDC, so the composed route never
  ran (no regression: µs-level reads unchanged). Evidence for part 2 is dev only: d-gemj rebuilt with the
  candidate, 4 KiB p50 339 to 3.3 ms, CPU 220x lower, store +8 KB.
- H3 controls PASS (npm strong, random default within 10%), but the A/A pair exceeded the 10% bar in 3 cells
  (Tomcat whole 1.13, gem r4k at 13 µs, random whole 1.09), so effects under about 15% are not resolvable here.
- H4 CONFIRMED, held-out squad Brotli pages: 107 of 107 replays emitted the page in one piece. Early stop or
  meta-block restart cannot shorten a Brotli range read for these writers (also 97/97 on dev).

## Negatives and tradeoffs
- Brotli restart state (RFC 7932: bit offset, 4-distance ring, p1/p2, window) only helps at meta-block
  boundaries, and these pages have one. LZ4 restart needs the encoder hash table (modelled, see IDEAS.md).
- The opt-in window cache makes repeated ranges 59-170 us but serial 64 KiB nested reads slower (8.5 to 12 ms).
- Part 3 only helps stores whose representations are rebuilt; existing stores keep the old (exact) path.

## Tests (`raw/tests.txt`)
New TestF39ConcatComposedRanges (fails on the pin), TestF39RingSizedToStream, FuzzF39ConcatRange (60 s);
focused seek, splice, ZIP, DF12 tree and authority range tests; FuzzRepCodecDecode and FuzzRepDecoders 45 s;
targeted race. Gates the assignment excludes were not run. All lab reads byte-exact against the original files.

## Adoption advice
Apply the patch to research/next as one change; run the project's own gates there. Part 1 is a safe local win for
every DEFLATE replay. Parts 2-3 matter for gem-like and wrapped-gzip objects; DF114/115 can build on the composed
reader for other parent kinds. Limitations: one host, four-version families, held-out evidence for part 2 missing.
References: RFC 7932 sections 9-12; LZ4 block and frame formats; Lepton (Horn et al.); Bille et al. grammar
random access; F34, F38, DF12, DF30, DF42, DF70, DF103.
