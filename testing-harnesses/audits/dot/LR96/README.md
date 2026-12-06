# LR96: split history is exact but not a general latency improvement

The periodic-fill controls substantially improved a purpose-built
repeat stream, but the sampled log/ELF/SQLite streams had zero
eligible 40-byte 1/2/4/8-period overlaps in their representative
matches. A text block was entirely described by external matches;
its hot work is different from a repeat-heavy block. Profiles and
portable exact controls are included.

Separating ordinary output copies and whole-dictionary copies from
the boundary fallback was more promising on fresh native ranges.
Copy-only paired elapsed was 0.839× at 4 KiB and 0.721× whole
on Zookeeper, 0.962×/0.990× at 4/64 KiB on Spark, and
1.028×/0.952× at 4/64 KiB on the other ELF. Previous fixtures did
not confirm this: 4 KiB was 1.203× ELF and 1.155× logs, and 64 KiB
was 1.102×/1.107×. Do not select the decoder.

Relative to the contiguous baseline: 1,152 clean/truncated
comparisons over 48 streams, 144 baseline truncation refusals
preserved, state and full output equal on accepted streams.
Fifty thousand copy geometry controls, including short-period
overlap and immutable prefix crossings, also passed. All actual
native packs independently verified no change to stored bytes or
local read results. No on-disk format or preferred-engine change.
