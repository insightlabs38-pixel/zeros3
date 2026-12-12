# MA2353: separate client response allocation from offloaded read CPU

The engine was unchanged. Compare the old benchmark's `io.ReadAll` with one fixed buffer per worker, exact-length verification and an extra EOF read. There were 24,960 byte-exact signed loopback responses across nginx and Zstandard source fixtures, 8 workers, warm whole and rotated 4 KiB lanes. Both client arms for each fixture/lane made the same GET count and moved the same payload bytes during profiled waves.

Over waves 1–64, whole-lane process allocations fell from 2.25–2.26 GB to 180–181 MB and rotated range allocations fell 20–22%. These are harness savings, not engine savings. Whole profile sampled decoder CPU was 1.76→1.71 s for nginx and 2.56→3.05 s for Zstandard, while its fraction increased from 47→54% and 56→74%. Runtime zeroing dropped below the top-24 list in both whole-lane profiles. The profile still includes intentional client and backend work; single profiles in fixed arm order are attribution samples, not reliable paired throughput estimates.

Use the exact-length client for future signed CPU comparisons. Keep the prior whole-body verification, response EOF check and all engine assertions. Reproduce via `bash ma2353/run.sh` and `python3 ma2353/analyze.py ma2353/raw/native.log`. Raw native log is split gzip/base64 with the decoded SHA-256; symbolized profiles are separate.
