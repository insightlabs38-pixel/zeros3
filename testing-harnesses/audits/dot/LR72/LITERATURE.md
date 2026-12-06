# LR72 literature: history locality and cut alignment

The [browser receipts](raw/browser.tsv) record access to full texts and the [publisher PDF copies](raw/pdfs.tsv) identify their exact content. These papers and project docs motivate experiments, not claims that ZeroS3 inherits their performance.

| Source | Transfer to this experiment |
|---|---|
| [Lore maintainer design](https://epicgames.github.io/lore/explanation/system-design/), storage and lifecycle | Incremental re-chunking can retain old exact boundaries; the byte content and recipe identity are different concerns. A matched predecessor boundary must be checked against the current archive layout, not presumed canonical across builds. |
| [RubikFS](https://www.usenix.org/system/files/fast26-huang.pdf), FAST 2026 §§3–6 | Exact storage density and unnecessary reads can pull in opposite directions; chunk grouping and hotness affect granularity. ZeroS3 cannot reorder the original object bytes, so separately price legal cuts, packed records and point reads. |
| [Cross-Backup First](https://www.mdpi.com/2079-9292/15/20/4712), Oct 2026 §§3–4 | A prior backup and the current backup have different reuse economics. Count exact record reuse only when the digest existed in an earlier version, not a duplicate that appeared earlier in the same encode. |
| [XLL](https://www.usenix.org/system/files/nsdi26-shawger.pdf), NSDI 2026 §§2–4 | Raw copies and actual writes at a different storage layer are not the same unit. Separately measure raw projected reuse, exact native component digest reuse and physical writes. No replication behavior is changed or measured here. |
| [GogetaFS](https://www.usenix.org/system/files/fast25-pan.pdf), FAST 2025 §§3–5 | Persistent fragment metadata is real cost. Include position-to-record bounds and catalogs; do not compare payload-only compression against a fully charged native baseline. |
| [XET draft](https://www.ietf.org/archive/id/draft-denis-xet-02.html), §§6–8 | Reconstruction terms and addressable ranges draw a useful distinction between byte verification and storage layout. Charge the actual records needed by the equivalent 4 KiB normalized window, and make restores exact under two catalogs. An IETF draft is not a final standard. |
