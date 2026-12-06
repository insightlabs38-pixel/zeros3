# MA139 first exactness and ownership evidence

The current native builder retains 4.194 MB of no-longer-needed raw data in a 64-record window when all inputs compress. At a controlled GC pause, observed live heap increase was 6.412→2.217 MB for generated compressible blocks and 7.642→3.447 MB for SQLite blocks, across three pairs each. All-raw records stayed at ~4.200 MB, an important zero-gain control. Every pack ID and chunk proof matched. Current method does not measure end-to-end peak RSS, and should not be read as an allocation or speed claim.

The minimal logical-length candidate passed the native pipelined repack crash test and five frozen packs match their base physical hashes. A separate row-array and mailbox reuse candidate is still in the A/B grid; the logical-only race build is running. Next: finish four-lane grid, secondary authentic held-out confirmation and correctness before deciding.
