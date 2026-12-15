# MA3654: sort only archive keys that emit prune receipts

Same ordered plan and all accounting; actual scoped apply
and reopen preserved every expected current and historic row.
Both ordinary and race passed. Two stock controls flank the
direct group sort and indirect index sort.

At 16,384 mostly protected keys (one selected), both stock
arms spent about 3.2 ms and allocated 1.58 MB; selected-only
spent about 0.20 ms and allocated under 1 KB. All five rounds
beat both stocks. Cutoff-only no-selection reached 1.38–1.56 ms
versus 4.42–4.66 ms. At 512 keys, sparse savings also transferred.

Unconditional routing is rejected. At 16,384 dense keys the
selected-only variants used 9.85–9.98 MB versus 8.27 MB and
took 13–16 ms versus 9–12 ms in medians. Disordered time
controls also lost. MA3660 tests a bounded bailout.
