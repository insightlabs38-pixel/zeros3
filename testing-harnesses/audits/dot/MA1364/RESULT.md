# MA1364: raw LIST scratch saves HTTP allocations, with fallback caveats

Test-only implementation uses the existing strict pack verifier
with a bounded request buffer; the original path handles compressed,
loose and unsuitable records. All signed XML pages were byte-for-byte
identical across the raw, compressed, loose and small-page cases.

The all-raw 1,000-row case used 1,174,320 → 858,896 B per HTTP
request and 2.40 → 2.34 ms median. All 1,000 rows reached the
fast path; wall favored it in five of seven pairs. Compressed
and loose cases each took fallback on every row. Those timing
pairs were mixed, and the small-page control also showed time
and allocation variation despite taking neither branch of the
trial. Do not ship an always-probe path from this evidence.

Next test a bounded raw-admission sample to leave entirely
loose or compressed pages on the original path. This remains
separate from the descriptor-pressure grouping patch.
