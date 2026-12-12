# LR689: Authority seal dictionary and offset budgets

[GOGETAFS](https://www.usenix.org/system/files/fast25-pan.pdf) is a useful reminder to price both metadata and owning storage. This is an accounting experiment, not its layout or a new ZeroS3 format. Measure each sealed group's existing descriptor bytes, elapsed offset from the preceding frame end, group-local per-content IDs, both, an explicit fallback byte, and DEFLATE level 1. Count 4 KiB file-block rounding on whole authority groups, not just the sealed index.

Use the LR685 actual public content IDs, three supersession patterns, one panel where all generated IDs are distinct, ordinary and short group targets, and wide versus one-piece records. Distinct control changes identities synthetically, not the source payload volume. Candidate shadow size is inspected before maintenance. No candidate is written to an engine file.

| 1 MiB groups | Candidate | Seal bytes | Whole-group allocated bytes |
| --- | --- | ---: | ---: |
| One-piece, repeated keys | IDs + gaps | −86.2% | −22.0% |
| One-piece, repeated keys | DEFLATE-1 | −81.2% | −20.6% |
| Wide, repeated keys | IDs + gaps | −79.3% | −2.7% |
| Wide, repeated keys | DEFLATE-1 | −74.9% | −2.5% |
| One-piece, unique IDs | IDs + gaps | flat | flat |
| Wide, unique IDs | IDs + gaps | −0.3% | flat |

Values are paired-family medians across applicable rows. The large number is specifically **uncompacted, tiny, heavily superseded journals**; regular reclaims remove repeated frames, so an all-unique control is a relevant end-of-life floor. In LR684, stock compaction physically reclaimed more than another in-place method in the dead-heavy fixture. No new format is justified without actual retained, post-compaction cohorts and measured index CPU.
