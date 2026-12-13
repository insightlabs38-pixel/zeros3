# MA2501: separate repeated local reopen cost from signed sync

The v1 local sync path opens/seeks/closes the source file for each missing chunk, unlike bulk which amortizes that work per batch. Extract the existing method exactly and compare naturally warm 4/64 KiB reads to positional reads through one already-open file. Use the exact official curl archive and the original tar bytes, duplicate stock arms, and validate disjoint concurrent range reads byte-for-byte. Do not claim safe integration from this method: a future candidate must preserve independent per-read chunk hashes and path/identity checks at commit, especially file replacement. No user file is accessed or mutated.

## Result
All 512 actual concurrent range comparisons matched across the two representations. At 4 KiB the shared-read method took 1.39–1.48 µs versus 3.22–3.43 µs; at 64 KiB it took 10.0–11.8 µs versus 12.7–15.2 µs. Per-read allocations fell from four to one. These hot-source single-read method numbers deliberately omit per-read path identity, checksum and network costs. Do not alter the live v1 path without isolating those costs and proving regular file replacement/mutation handling separately.
