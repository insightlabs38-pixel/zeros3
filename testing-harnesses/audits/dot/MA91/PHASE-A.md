# MA91 phase A: Actual page header and configured budget behavior

With a normal Arrow page carrying 3,632 bytes of statistics/header data, the direct parser returned success even when configured to allow 3,631 bytes. Both direct parse and chunk scan now return the configured limit error; the exact 3,632-byte boundary accepts. On a real 8,192-chunk footer constrained to 10 chunks both paths return the same limit, but rejecting before row-group construction uses about 1.21 MB instead of 2.77 MB and 0.19 ms instead of 6.82 ms on warm in-memory trials.

In 25 genuine Parquet fixtures, checked footer metadata and PageHeader byte/field digests match. On the 1,024-column case, adaptive probes read about 1.71 MB rather than 5.61 MB with the same 16,384 calls. Fixed 128-byte probing worsens the long-statistics source. A separate lookahead that skips re-reads can silently miss an intentionally injected late I/O failure, so it is not selected. The plain original late-read path and the adaptive probe both report that failure.

Next: confirm bounded 8 KiB adaptive hinting with mixed-size headers and measure the encoder-only reusable page descriptor under complete native and signed output checks.
