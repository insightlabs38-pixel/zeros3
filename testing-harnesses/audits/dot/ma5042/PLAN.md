# MA5042: allocation floor for small ready-unlink sets

After ready-only sorting removes key concatenation, ordinary cap-eight
work still grows a heap slice. Screen stack-backed 8 and 16-entry
buffers, and an exact-capacity two-pass alternative for large ready
counts. Do not return the slice from the benchmarked function:
the real unlink loop consumes it in the same stack frame. Use the
exact MA5038 comparator, deterministic full-digest keys, sparse and
dense ready sets, and exact visit order under normal/race. No production
patch unless a clear savings persists on both common and stress
controls without a code-size or CPU trade that outweighs it.
