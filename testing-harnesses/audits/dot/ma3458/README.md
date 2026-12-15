# MA3458: per-stream sender HMAC reuse, held as an experiment
The sender-only trial resets the MAC for each signed frame with the
same per-request key. The canonical strings, previous signatures,
body digests, signed frame boundaries and receiver are unchanged.
Both lanes matched 2,048 sequential signatures, three independent
[AWS published signing vectors](https://docs.aws.amazon.com/AmazonS3/latest/API/sigv4-streaming.html),
and real signed transfer data and verified-prefix behavior.

Six rotated ordinary pairs, four warm streams per measurement:
- 128 x 97 B: allocs 11,276 to 9,746; bytes 1.45 to 1.25 MB.
- 32 x 4 KiB: allocs 3,580 to 3,198; bytes 615 to 548 KB.
- 8 x 64 KiB: allocs 1,676 to 1,584 but bytes essentially flat.

The instrumented wire buffers were the same in both arms. Median wall
time was worse at the highest record counts despite four of six
favorable pairs; 3/6 time wins on each of the other two shapes.
Keep this as reproducible sender research, not a default or an
end-to-end scaling claim. Prioritize the larger decoded-buffer and
planner-allocation findings.
