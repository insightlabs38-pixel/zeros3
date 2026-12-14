# MA2882 — Decode exact compact boundaries without a transient wide table

MA2879 reduced reported resident run metadata 19% on full signed
million-row reopen, but building the narrow representation after the
original wide array added 1.6% transient allocation. Try constructing
compact boundaries straight from the existing checksum-verified raw
table. On any offset overflow, use the normal wide representation.
Run the same monotonicity, fingerprint-position, and row checks on
the decoded boundaries. Do not change disk bytes.

Compare flat, post-decode compaction and direct compaction in the
same native test. Charge full reopen allocation and exact signed
read servicing. A small change in signed latency is not a default
speed claim.
