# MA1346: sample and rewrite populations diverge on shared raw packs

A 100-record raw source shares 20 valid records with an earlier
pack and owns the other 80 primaries. The sampler sees all
physically live records, but gainOf applies that estimate only
to primary live bytes. The exact comparison encodes every verified
primary using the same production compressor. It is a source
pricing comparison, not a whole-store repack or WAF claim.

With compressible shared records and random owned records,
all eight trials estimated about 121.3–121.7 KB reclaimed and
crossed the 104.1 KB selection threshold. Exhaustive primary
encoding found 83.3 KB of reclaimable bytes in every case,
below the threshold. Random/random controls rejected 8/8
correctly, and the reverse text-primary control admitted 8/8
correctly despite an underestimate.

The next isolated test aligns the sample population with
what this source would actually carry. The existing fully-live
dense-index optimization is independent; do not make a global
policy change from these constructed overlapping packs alone.
