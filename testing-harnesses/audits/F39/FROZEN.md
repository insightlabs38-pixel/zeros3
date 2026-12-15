# F39 frozen specification

Frozen at UTC 2026-12-15T09:15Z, before any held-out family is fetched or scored. Pin b82b981af.
Candidate: `patches/f39-candidate.patch` (sha256 960e3c9b98d20f46fb7ba6bbac2b9d7783f41144ecf3f366d337f3402f9fe545):
ring = reconstruction ring sized to the stream's plaintext; compose = concat range reader composed through derived
children's own range readers, root concat in authority range reads, gzip seek index recorded for nested containers.
Everything measured before this file is exploratory (dev families d-*, controls d-ctl-npm and ctl-rand).

## Held-out families (untouched until this commit is pushed)
- h-gem: RubyGems sqlite3 x86_64-linux-gnu 2.9.5, 2.9.6, 2.10.0, 2.10.1 (tar > gzip > tar), policy default.
- h-tomcat: Maven Central org.apache.tomcat:tomcat 10.1.60..10.1.63 tar.gz (gzip > tar > jars), policy strong.
- h-pq-br: pyarrow brotli Parquet over HF squad train (rows 40000, 4 versions, seed 393), policy strong.

## Arms and procedure
Base = pin + lab instrumentation; cand = pin + candidate + the same instrumentation. Base reads stores built by
base; cand reads stores built by cand (the nested seek index is a build-side change). Same host, GOMAXPROCS=4,
F39_SEED 3939, 96 r4k reads, classes r4k, edge, serial, whole; order A B A B (two rounds each) plus one A/A pair
(base vs base). Every read is compared byte-for-byte with the original file (harness fatals on mismatch).
Metric per class = median over rounds of the warm pass: p50 latency, CPU per read, allocated bytes per read.

## Hypotheses and bars
- H1 ring (h-tomcat strong): r4k alloc/read falls >= 5x and CPU/read >= 1.3x; r4k p50 and whole p50 no worse
  than +10%.
- H2 compose (h-gem default): r4k p50 falls >= 10x; edge p50 falls >= 5x; whole p50 no worse than +10%; physical
  store bytes grow <= 1%; build optimize CPU no worse than +25%.
- H3 controls (d-ctl-npm strong, ctl-rand default): cand within +-10% of base on r4k p50; A/A pair within +-10%.
- H4 Brotli replay (h-pq-br strong, if pages are admitted): every page replay emits its output in exactly one
  piece (one meta-block), so early stop or meta-block restart cannot shorten a range read. Refuted if more than
  10% of replays emit more than once.
A hypothesis passes only if every bar holds and every read is exact. Anything else is reported as measured.
