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
