# MA2204: Combined qualified remote read-index and prefetch patch

Apply `df81-remote-index-and-prefetch.patch` to DF81 commit `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Candidate engine Git blob `61012a39cbfb5003510cc92a605390a3106aad6f`. The two independently tested changes from MA2193 and MA2198 are combined with one source-fingerprint refresh because the independent patches both touch that generated stamp. No wire-format, producer digest, cache policy, prefetch grouping, or decoder change.

Zero-fuzz application, 10 focused tests, 9 focused race checks, 236 measured exact signed responses per suite (cold and warm across both fixtures), unchanged producer digests, and Linux amd64/arm64 builds. To reproduce, add `ma2193_test.go` and `ma2198_test.go` from the adjacent directories and run the union of their documented matchers. This is not a full root-suite run.
