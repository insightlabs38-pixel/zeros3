# DF49 Zstandard audit decisions
Native pin and application order: [RECENT_DF49](RECENT_DF49.md). These are audit diffs, not writes to engine development or release branches.

| Put first in integration | Evidence | Scope |
|---|---|---|
| [Value-return reverse reader](MA455/VALUE.md) | 48–212 isolated allocations →0; exact native archive replay | Literal and sequence readers, no format change |
| [Immutable predefined FSE](MA459/SELECTED.md) | Concurrent native model/seek proof; 13,248 B eager | Shared tables only; instance-local dynamic tables remain lazy |
| [Sequence verifier reuse](MA460/README.md) | 87–95% fewer allocation events; 11–19% fewer allocated bytes | Selected; encoded model units identical |
| [Bound model setup to requested blocks](MA461/README.md) | 29.8→1.64 MB allocated for one exact 4 KiB range | Independent, applies when model is needed only after the range |
| [Check the match prefix only](MA457/README.md) | Real archive and binary exactness; several timing wins across orders | Selected; no storage or general latency claim |
| [Compact FSE inverse rows](MA456/README.md) | 7.30M oracle cells and lower parser allocation volume | Parser-only candidate; benefit did not transfer to native sparse reads |
| [Bound history ring to visible plaintext](MA463/README.md) | 9.3–40.6% fewer allocated bytes across eight native seek panels | Encompasses MA461; forward qualification in progress |

Not selected: [buffered lookup](MA455/README.md), [two-output table](LR242/README.md), [periodic copy gate](MA458/GATED.md), and [full-match XOR](MA457/README.md). Keep precise negative receipts; do not add tuning switches for gains that didn't transfer.

[Granularity report](LR243/README.md): do not extrapolate a small-frame storage premium from another compressor or corpus. These measurements used libzstd, not ZeroS3's stored original-compressed-byte semantics. [Restart queue](ZSTD_RESTART_QUEUE.md) and [coverage](indexes/DF49_ZSTD_COVERAGE.tsv) record the next bounded audits.
