# MA3352: narrow native journal Peek to pure scans

Borrow a payload only when it is already buffered and neither a
keeping consumer nor an apply callback is present. Replay callbacks
retain the isolated copy path, avoiding aliased backing with the
next physical frame. Compare genuine journal extents, complete,
truncated and CRC-damaged cases, with keep/callback control.
Retain the stamp, ordinary/race, both builds and exact inverse.
Do not claim a reopen improvement from LR906's scan-only timing.
