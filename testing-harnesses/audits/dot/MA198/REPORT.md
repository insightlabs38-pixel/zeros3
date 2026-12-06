# MA198 complete: bounded persisted locator metadata reopen

Decode the existing serialized metadata in reader-buffer views instead of
materializing fingerprint/table and pack sections in full. Keep both CRCs,
check monotone bounded table entries before using them, and retain pack
identity, sorting and rows-accounting validations. Allocate the pack list
once. A run's on-disk bytes, resident layout, later row verification and
recovery path are unchanged. The scratch cap is 64 KiB per open run.

**Native ext4, warm OS page cache:** 1M rows in four runs, 36 alternating
samples/binary: isolated run open **6.87→4.36 ms** and
**10,654,880→3,513,696 B** allocated. Whole shared open at P2:
**9.92→8.07 ms**, **16,680,512→9,539,312 B**. At 1M/two runs
whole P2 was 8.57→7.65 ms, 14,567,744→9,388,960 B. At 4M/two runs P2
isolated was 13.81→12.92 ms and 23,373,200→10,736,768 B; whole open
18.78→17.41 ms and 29,918,192→17,281,760 B. The same resident bytes
and exact digest answers were checked. Allocation savings are total
allocated bytes per open, not a process peak-RSS claim.

**Controls:** 128K/two runs first panel showed +0.125 ms, but calibrated
with all six orders and an identical baseline alias it was
1.72/1.72→1.56 ms at pinned P1 and 2.35/2.53→2.03 ms at P4, at roughly
2.4 MB fewer allocations. The 8/32/64/256/1024 KiB screen found 256 KiB
somewhat faster in one phase panel, at ~0.8 MB extra per four-run open;
64 KiB is the measured balance. Preparation of the 128K fixture generated
valid persisted runs; the MA197 initialization helper then reported its
larger fixture size assertion. All actual 128K timed opens independently
verified the two runs and exact positive lookup.

**Qualification:** DF21 differential, stale, lifecycle and crash/reopen plus
collision and strict search oracle under race (50.157 s); standalone and
single-file vet clean. Patch reapplied byte exactly to MA197. Exact SHA-256
`dc8c10b98662ac508a887e0967930973cae16e809bf22e0083fc7d4bbe535633`.
