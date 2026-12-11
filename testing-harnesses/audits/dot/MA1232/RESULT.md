# MA1232: signed ReaderAt multipart positive-path qualification

The stock buffered sender and the serial, fixed-length ReaderAt sender both stored exactly **32,813,195 bytes** on a signed ZeroS3 loopback origin. Two parts, final part 16,035,979 bytes; full signed readback SHA-256 `6ffa61ddeb208e7d0f4165af2e31a1b4448afe23585e2a8568f46b9ad8521b43` in both cases, with exact HEAD lengths.

This is a native transport-correctness screen on pinned DF69/70, Go 1.27.0. It uses ordinary SigV4 with the corresponding precomputed part digest and declared length, with an explicit loopback guard. The reader-backed request observes body close before the test releases file handles. Startup and completion reuse the normal signed XML path. The same extent view is supplied to both arms; the input archives are independently checked by the runner.

No engine code changed. The reader arm is serial and has no transport-retry claim, so this does not establish equal-concurrency runtime, client peak heap, retries, or real-endpoint performance. MA1228 remains the isolated allocation receipt, not a network allocation result. MA1234 compares equal slot caps with more than one wave.
