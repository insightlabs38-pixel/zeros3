# DF237 ideas (beyond the mission)
- Serve a tabix index (.tbi) and bgzip framing computed from the pages, so htslib, IGV and bcftools read a generation by its S3 name.
- A compaction generation that rewrites items so that removed records' bytes can be collected, with the root unchanged by construction.
- refget sequence digests for contigs when a reference is attached, so collections built on differently named assemblies can be joined.
- htsget (GA4GH) answers over the same pages, for clients that already speak it.
