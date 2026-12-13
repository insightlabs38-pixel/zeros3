# LR758: bounded native Gear and hashing, including file I/O

LR757 timed only boundary discovery on bytes held in memory.
Exercise the actual stock streaming CDC code (extracted verbatim
including its pooled buffer), then test 4 or 8 MiB windows, up
to four candidate/hash workers, carry only the unfinished final
chunk, and require every exact offset/length/digest. Include raw
archive files and the original gzip readers; archive inflation is
timed in the gzip arm, fixture generation is not. Capture real
process CPU and allocations alongside wall time; benchmark does
not include uploading, the S3 protocol, or cold filesystem I/O.
Audit experiment only; no format/default change.

100 real file arms plus the edge suite under race passed; exact
ranges and SHA-256 matched everywhere. Median duplicate stock and
4 MiB parallel-scan/parallel-hash wall times (ms):
CMake raw 90.71/89.95 -> 68.63; curl raw 28.65/28.78 -> 20.88.
Process CPU grew from 91.73/91.97 -> 148.96 ms and from
28.75/29.89 -> 45.04 ms respectively. Allocations rose about
0.55–0.62 MB to 4.27–4.38 MB. The 8 MiB lane was worse on raw.
With gzip input, the best 8 MiB median was only 3–8% faster
than the faster stock duplicate, with additional CPU and memory.
Parallel boundaries with serial hashing slowed both raw fixtures.
Keep the stock default. Test a two-buffer scanner/hash pipeline
instead of spending extra CPU enumerating potential Gear cuts.
