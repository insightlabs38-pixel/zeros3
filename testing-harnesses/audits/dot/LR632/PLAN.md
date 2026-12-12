# LR632 — coalescing versus concurrency at equal application window bytes

The signed S3-style GET endpoint only accepts one contiguous
range per request. AWS's [GetObject API](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html)
does not support a request containing several independent ranges.
Its [performance guide](https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance-guidelines.html)
recommends parallel range fetches, so a serial comparison alone
cannot determine the best latency policy.

The reconstruction harness controls for staging work: every arm
gets the same ordinary signed bodies, uses the same output
construction, fsync and complete pack verifier, and must produce
identical pack bytes. It rotates four arms: one 4 MiB worker
with exact ranges; one 4 MiB worker with merged ranges; four 1 MiB
workers with exact ranges; and two 2 MiB workers with merged
ranges. Vary 0 and 15 ms additional loopback delay and two archive
families. Four rotations count exact signed requests and wire
bytes separately from timing. Window totals are all 4 MiB, not
equal total process peak RSS: HTTP buffering and goroutine memory
can vary with concurrency.

The real restore patch uses only serial coalescing with a strict
density gate. This test is a research screen for future transport
policy, not a proposal to change whole-restore concurrency.
