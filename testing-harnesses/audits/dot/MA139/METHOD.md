# MA139 reproduction

Reconstruct MA137 preferred source from RECENT_DF44.md and verify BASES.txt. Use a disposable Go root holding the original test suite. Compile baseline as-is and each exclusive patch in a separate copy. Add harness/stage139_test.go before building each test binary. design139.py plus gofmt duplicates the exact variants. Do not stack logical/recycle on top of both.
 
Run all four native binaries with TestMA139Cancel (three repeats per mode) and run harness/run_139.sh with the absolute directory of the four binaries and the SQLite amalgamation. Test data is newly allocated at the stager's read boundary and digest-verified. The five workloads are 195 x 64 KiB strongly compressible/forced raw/mixed/SQLite records and 1,537 x 256-byte raw records for overhead sensitivity. Pack finalization includes fsync; real reopened per-record digest, codec and size checks occur after the measured operation. All cases use two Go workers and recorded affinity CPU 0–1.
 
The heap lane forces GC after the first window is fully prepared, in the same pause callback before the next window is submitted. This identifies extra retention of prepared rows; it is not peak RSS, CPU time, allocation savings, or whole-store memory. The time/total-allocation lane does not force a GC mid-pipeline. Baselines use the same fixture, warmup, and policy; some runtime/host variation remains.
 
Concatenate raw/grid-part-*.tsv, then run stats139.py on the result. It requires full matching phase cardinalities and exact IDs, charging and record counts. The timing confirmation separately alternates three validated source variants against SQLite, NYC taxi Parquet and the Go executable, both at GOGC=73 and off. GOGC-off is an attribution control, not a deployment recommendation.
 
Independent failure injection saves the original partial-read byte count (including seven bytes on a failed read), tests window cancellation before starting another, and verifies that budget exhaustion or skip refusal drains a concurrently prepared next window. Error receipt expectations are shared between baseline and alternatives.
