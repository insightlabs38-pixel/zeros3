# MA2074: account for local decoded frame buffers
In the MA2063 signed lifecycle, sample the existing per-body
`xdFrameBytes` charge against the estimated allocated op capacity and
decoded byte-array capacity. The latter remains live only when a literal
or residual aliases it; LZRC's dictionary prefix would additionally be
retained. Store-wide compiled programs copy their own packed data and
are outside this ledger.

The 24 raw decodes charged 19,060 B, compared with 25,496 B if
retained. The 66 DEFLATE decodes charged 848,666 B versus 1,409,088 B
if retained. Actual local retain calls: 16 raw and 40 DEFLATE; this is
not a heap sample of those exact retained frames. No LZRC was encountered
in this workload, so there is no measured dictionary-prefix claim.
MA2076 joins the allocator estimate to the actual local admissions.
