# MA3412: avoid per-unit verifier scratch and retained wrapper bytes

MA3407 held segment layout constant and found authenticated scan
and unit reading still dominate warm shared-open profiles. Keep
exact physical reads and full SHA/HMAC verification. Price two
independent changes inside readTxnUnits: reuse one hash-output
buffer and retain only authenticated tail/frames rather than the
whole encoded record. Validate all lifetime aliases through
multiple real windows, signed-owner native replay controls and
the existing mismatch/refusal oracle. Isolated segment unit
read costs, not full reopen or a changed trust policy.

## Result
1,536 genuine units across read windows: stock 558,008 B and
1,550 allocations; compact owned payload only 435,128 B with
1,550; reusable HMAC output only 508,856 B with 14; combined
385,976 B with 14. Ordinary median ~0.626→0.588 ms, a small
reader-only timing change, not a whole-reopen claim. Both
ordinary and race preserved returned tails/frames, plus real
shared-open and contradiction controls. MA3416 advances the
same authentication and I/O with shorter owned state; it adds
independent physical unit rereads in its gate.
