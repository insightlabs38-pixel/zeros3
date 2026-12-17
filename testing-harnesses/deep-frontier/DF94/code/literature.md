# DF94 literature notes (what was actually read, and what transfers)

- **Ddelta** (Xia et al., Perf. Eval. 79, 2014; open PDF cswxia.github.io/pub/DElta-PEVA-2014.pdf, read in full).
  Gear CDC cuts base and target into ~32 B strings, Spooky fingerprints index them, a hit is memcmp-verified, then
  bytes are scanned greedily outward from confirmed duplicates (and from both ends of resemblance-detected chunks).
  2.5x (Xdelta) / 8x (Zdelta) encode speed at about 90% of their compression ratio; the loss is CDC boundary drift
  (near-identical strings get different fingerprints) that the adjacent scan only partly recovers. Transfer: the
  dcore matcher already extends both ways from every hit; the open question is only the probe/anchor density.
  Content-defined anchors at 1/2..1/8 density are our s1..s3 / i1..i3 lab variants.
- **Finesse** (FAST'19; USENIX PDF text extracted). Chunk-level resemblance: features from fixed sub-chunks grouped
  into super-features instead of N linear transforms; 3.2-3.5x faster feature computation, comparable ratio. Targets
  candidate *selection* features. ZeroS3's region discovery features cost 0.4 s of a 19.7 s cold dev pass (2%): not
  the bottleneck (as DF81 found).
- **Odess** (ICDE'21; IEEE page not retrievable, journal version TOS 2023 abstract). Content-defined sampling of
  Gear hashes before transforming: ~31x faster than N-transform, ~7.9x than Finesse at resemblance detection.
  Again a selection-feature technique; transfer is the principle "sample hashes by content before expensive work".
- **Argus** (ACM TOS 22(1) 2026; ACM DL refused; abstract plus a 2026 arXiv citing paper, arXiv 2611.22847):
  content-samples fine-grained Gear hashes, partitions them into content-dependent bins, takes a transformed
  minimum per bin as a plain feature (no super-feature grouping); higher detection accuracy than Odess/Finesse.
  Selection-side again; ZeroS3's posting index already keeps plain positional features.
- **Sonic** (Computers 15(9) 607, 2026; open access, read): chunks below 70% similarity carry ~60% of redundancy and
  super-features miss them; indexes individual features in a bounded table (2^16 buckets, FIFO cap N=10..40,
  M=8 features) and picks the candidate sharing most features. Lesson for DF94: a fast matcher that drops
  low-similarity candidates loses real bytes -> quality must be judged on final bytes, not candidate recall.
  Its N/M were not copied; ZeroS3's bucket bound is Slots=4 per anchor hash and was left as is.
- Assumption gap: all five target fixed/CDC chunk dedup pipelines (select one base per 4-8 KB chunk). ZeroS3's cost
  is the byte-level matcher over whole objects (single or union bases) run for 3 locality policies, plus per-base
  index construction. The transferable ideas are about probe density and anchor sampling, which DF94 measures
  directly on captured real calls.
