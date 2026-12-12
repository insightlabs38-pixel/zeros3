# MA2347: clean planned output arena for verified remote read indexes

Pinned DF82/83 source 0796cc9ed88035b0f0ab2eb330faddd6a65dd936. Build one exact-sized sidecar buffer after counting layout entries and payload bytes. The writer keeps raw digest checks and the full pack SHA proof, validates native table widths, indexes only cited dictionaries and preserves serialized bytes. Reads headers for planning once, then checks the full table when filling the arena. No alternate codec, remote sidecar version or layout change.

The prior paired MA2341/MA2342 tests emitted identical bytes in 1,792 builds in each test. Planned output kept the native packs' 26–29% ReaderAt-call reduction and used 40–57% fewer allocated bytes in that builder. These are not full offload throughput measurements.

Clean engine `853a026005fd39f786450a4cc3d23ec34baa8cac`: eight focused tests, including signed loopback offload/read/recall/collect and cited native dictionaries; three focused race tests; producer stamp regenerated; exact patch reapplication and Linux amd64/arm64 builds. No full suite, upstream unchanged. This patch supersedes the MA2338/MA2341 experimental writers but is independent of the serving-path patches.

Reproduce from the pinned base and previous published generator files with `bash ma2347/run.sh`. See the raw phase receipts and patched-engine hash.
