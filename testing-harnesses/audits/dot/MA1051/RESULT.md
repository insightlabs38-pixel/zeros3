# MA1051: exact compact COPY ordering in packed authority proof

Hold. For three immutable packed windowed fixtures, 36 exact full authority proofs plus separately verified signed whole and 108 signed sparse reads. Compact per-frame COPY order with capped queue, optional disorder gate, and unchanged frame/whole digests. Do not claim serving path speed.

- At 32 cached pages, full-order curl logical bytes 109.5→69.6 MB (−36.4%), nginx 37.0→25.9 MB (−30.1%), jq ~3.4% lower. Compact queue reduced the earlier large allocation premium to ~0.5–2%, but local pack ReadAt calls and returned bytes were exactly unchanged on all these arms (curl 187 and ~3.38 MB, nginx 79 and ~1.50 MB).
- Proof's verified piece cache already prevents logical base pages from corresponding to repeat physical reads. Timing was mixed around controls. Do not switch the stock order based on logical counters.
- Natural migration may choose other authority modes, so this attribution explicitly materializes a native, proved pinned-base ZW3 archive. Signed whole normally uses the optimized ranged context and never hit this page-view experiment. Preserve both early scope-correction logs.
