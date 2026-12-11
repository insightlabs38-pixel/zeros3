# MA1342: cloned pack residency still prevents a cold-I/O claim

Each attempt reads an independent byte-identical pack copy in a
new fixture directory, syncs the file, requests targeted page
eviction, and checks mincore before loading its index. No shared
store state or operating-system cache flush is used. Exact sampler
decisions and number of payload bytes still matched.

For the 65,536-, 2,048-, and 128-record packs, mincore reported
all 3,137, 2,083, and 2,051 file pages resident before each
measurement. All process read_bytes deltas were zero.
The capped-memory stream still improves dense allocation
(5,009,104 → 692,240 B on the widest case), but physical cold
I/O was not established. A separate synced scratch-file control
did evict successfully; don't generalize this result to every
file on the runner. Test a one-pass digest-only alternative
instead of assuming the second index pass is free on cold packs.
