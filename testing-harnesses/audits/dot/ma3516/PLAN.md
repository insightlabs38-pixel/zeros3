# Amortized multipart membership after a truly wide empty delete
The MA3510 signed probe observed ~0.96 ms of locked scanning with
65,536 unrelated active uploads (45 us at 4,096). Evaluate a
temporary sparse per-bucket count only after the first full
negative scan at 16,384 uploads. Explicitly price its cold extra
scan separately from steady signed deletions. Drop counts below
8,192. No disk format, new durable field or open-time index build.

A Store-local count follows existing insertion/removal after
durable journal append, both complete replay formats, abort,
and legacy records. Wholesale checkpoint maps invalidate it.
Rebuild from visible authoritative uploads after reopen. A small
exact test uses a lowered lab threshold to exercise real part
completion, abort, V4 consolidation/reopen, preservation of
independent uploads, and dropping to nil. Huge test inventory is
synthetic; not a throughput or operational-default recommendation.

Do not assume compatibility with MA3220's older experimental
multipart listing roster: that test cached whole-upload pointers
and MA3223 measured retained part graphs. This design holds only
bucket-name keys and scalar counts; if a future roster index is
already authoritative, compare against reusing it rather than
stacking redundant derived structures.
