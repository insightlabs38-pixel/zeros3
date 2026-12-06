# MA156: calibrate what the cold dictionary selector claims to save

LR93 tested additional 8/16 KiB COVER suffixes without changing the
selector. In a real held-log training pack, the current score chose
16 KiB when it was offered, yet the actual staged file grew from
56,366 to 68,733 bytes relative to 32 KiB. Withholding study: the
32 KiB binary dictionary improved the same training pack while making
its separate short held pack larger than no dictionary. Distinguish
this distribution/amortization effect from same-pack mispricing.

Audit three separate mechanisms: LZRC-only costs vs exact record
framing, raw/Deflate fallback, and both dictionary records; first-block
sampling that may misprice multi-block records; and fixed-score pricing
plus bounded deduplication of probe admissions to finance stronger
qualification. Measure all alternatives by actual pack byte regret
against an oracle using the existing writer. Do not choose from held
measurements. Verify through native rebalance, local and remote range
tests, and repeat on wider held cohorts. No changes to format or reader
agendas; no default unless byte/maintenance gates both pass.
