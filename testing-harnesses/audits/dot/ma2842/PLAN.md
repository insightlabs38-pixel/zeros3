# MA2842: eliminate a duplicated length in lab raw-record headers

Separate the 40-byte raw-index savings from a second reversible raw-only
idea: retain the complete V2 digest anchor, but store the provably equal
raw lengths once, with implicit codec and checked reserved byte. Test a
12-byte record header instead of 16. Remap offsets, keep the full digest
in each index row, and prove every reconstructed payload and record
header against the original physical pack before reading it.

Write synced lab files only, with a footer production rejects. Test
warm real file read and digest proof across a stock and index-only
control, using complete header+payload reads and a separate metadata
read. Count actual allocated blocks. This is an audit experiment, not a
new ZeroS3 format, full verified reopen, or remote rollout.
