# MA3704: exact pressure result; no verified cold-device arm

Every paired plan matched, with no journal change, on the
same sealed 65,536-row Linux clone. Separate smaller exact
checks passed under race. With the namespace cache disabled,
stock made 256 checked page reads versus 510 for capacity
reservation; at 16 MiB both read 256. Every measured arm
showed zero process read_bytes, even after DONTNEED. The
hint therefore did not establish a cold-device comparison.
Do not infer the second pass costs zero physical I/O.

Positive controls on the same workspace did distinguish
device reads: an 8 MiB test file went from 2,048 resident
pages to zero after an eviction hint and the next buffered
read counted all 8 MiB. A separate copy of the same 6.27 MB
namespace checkpoint went from 1,530 pages to zero, and its
next direct file read counted 6,266,880 bytes. Those validate
the accounting method, not eviction during the live engine
operation. MA3716 measures live descriptor residency and
tests a one-pass alternative to extra checked reads.
