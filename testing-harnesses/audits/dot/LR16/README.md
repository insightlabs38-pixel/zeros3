# LR16: checkpoint coverage and bounded replay verification

**PROMISING, not a new recovery policy.** Eight full papers and an October 2026 draft exposed a distinction that matters for ZeroS3: an adopted checkpoint skips applying covered records but still reads and verifies the old prefix. Local measurements keep both obligations. Tested on qualified DF33 `0905867`, with real distinct-object and 128-key overwrite histories in legacy and grouped journals.

| Question | Result |
|---|---|
| Does partial coverage buy a faster native reopen? | At 25% coverage, compared with no checkpoint, effects were mixed across four workloads (−30% to +55% time) and allocated bytes increased ~32–39%. At 87.5% coverage, all four were faster (24–48%) but allocated ~16–27% more. |
| What does a full checkpoint buy? | 34–52% faster in all four 2,048-write warm reopen mixes; 185–201 KB checkpoint. Allocation rose ~20% on distinct writes and fell ~3–4% on overwrites. |
| Is more frequent publication worth it? | The first full publication took 3.2–4.5 ms, versus measured 2.2–7.2 ms saved per later open; modeled continuous break-even 0.47–1.59 opens. Advancing a nearly current checkpoint took 2.5–4.6 ms and amortized over ~2.1–27.2 opens, depending on the mix. No blanket cadence rule. |
| Can we verify all the same bytes with less scratch? | The 256 KiB per-lane patch cut **native reopen allocation 10.3–14.2%** across eight five-pair cells. Time ranged from −7.2% to +15.5%; the grouped overwrite/full-coverage cell was the largest regression. This is an allocation patch, not an overall speedup. |
| Can limiting parallel verification save memory without a time cost? | At 96 MiB and four Go threads, two lanes used half the allocation of 256 KiB/flexible lanes but took ~57% longer. Flexible 256 KiB used ~75% less memory than stock on the isolated hash. No worker cap selected. |

This work does not skip any hash, replace the binding, edit the WAL format, or parallelize mutation application. The retained prototype only bounds read scratch and avoids setting up workers when publishing an already covered aligned prefix. Exact tests compare native object digests, retained history, journal end and sequence over twelve coverage/shape cases, plus full independent checksum arrays. The stand-alone patch is not recommended as a default without repeating the grouped overwrite holdout on representative storage.

The three big gates for a follow-up are cold/eager I/O vs warm page cache, write-amplification cost during ordinary duty, and verified grouping of independent redo. A signed external checkpoint draft does not justify trusting a local cache or truncating the log. See [source map](SOURCES.md), [reproduction](REPRODUCE.md), [paired evidence](raw/paired-gates.tsv), [publication costs](raw/publication-economics.tsv), and [patch](patches/proof-buffer.patch).

Qualification on the exact applied candidate: four focused and three race-enabled top-level tests passed (including the 12 per-store equivalence subtests), and the single-file stdlib standalone build succeeded. No full repository suite was run.
