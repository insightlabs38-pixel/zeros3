# MA125 active checkpoint: real streamed record budget witness

At the default logical plan limit of 8 MiB, the actual packed DEFLATE fixture queued 16,121,856 logical bytes (15.375 MiB). The raw fixture reached 8,519,680 bytes. Valid returned bytes still matched; this is prospective admission and retention, not a content failure or an RSS measurement.

Split planning and whole-run fit planning kept the 8 MiB bound. The selective fit lane retained the three native pack runs on the 18.375 MiB fixture; split used five. A deliberately tiny 127-byte budget previously admitted a 59-chunk/7,733,248-byte run, whereas capped-fit and split admit only the first unavoidable 131,072-byte chunk. Verified full, trimmed and short ranges, including authentic pack indexes and loose reads, passed the initial baseline and split controls. Signed/close/race and paired timing qualification remain.

Queue pop clears the slot before advancing. An early assertion kept a reference to an abandoned backing array even after append moved its live entries; this gave a false positive in verify-fit.log on loose records. The current test checks the actual dequeued slot immediately and distinguishes whether the original tail remains live. Inline singleton task results and run policy variants are preserved but not yet selected.
