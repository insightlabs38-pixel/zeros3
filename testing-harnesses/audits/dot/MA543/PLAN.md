# MA543: count requests whose hard-codec replay cannot overlap another page

No engine changes. Audit selected MA524's existing ordered hard-page queue. A nonhard segment drains the queue before work; a hard page by itself at that barrier has no useful in-request overlap. Count true isolated runs among normal native range reconstruction on actual PyArrow Brotli q6, q11 and LZ4 fixtures, plus Snappy/Zstd controls. Compare 64 exact ranges at each 1/4/8/64 KiB, with input and recipe pins. Price potential preparation clones by uncompressed byte geometry, not claimed allocation measurements.

Only propose implementation if isolated hard jobs dominate 4 KiB on two strong real shapes and there is enough opportunity. A candidate must preserve the same global replay semaphore, native codec settings, error/writer order, and serial/parallel correctness, and avoid altering a work-bearing queue. Mixed and large native reads remain controls.
