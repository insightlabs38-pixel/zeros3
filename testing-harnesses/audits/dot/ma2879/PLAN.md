# MA2879 — Applied compact resident bucket boundaries with signed reads

LR809's exact byte offsets reduced native retained bucket-table bytes
about 72%; large mixed and hit fingerprint-span CPU also improved.
Apply the runtime-only representation to opening runs with at least
65,536 rows where every contiguous 32-position group fits in a byte.
Leave the full table untouched on overflow or smaller runs. Update
span, batched span, row-location verification, and resident size
accounting together. Never change the serialized table or row CRC.

Use the default million-row native corpus. Compare full reopen cost
and actual signed 4 KiB serving cost in the same binary; exact pack
bytes, deep verify, and signed response bytes are mandatory. This is
an applied experiment, not a released format change.
