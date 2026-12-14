# MA2936 · Validate fully superseded seals without allocating frame rows

MA2932 leaves the full CRC scan in place when a sealed, still-indexed
victim has zero current deciding bytes. That scan constructs a typed
row per frame only to discard all the rows. Try parsing every frame
with the same CRC/hard bounds, checking the ordinary footer and
physical frame byte total, without manufacturing rows. A partial,
unexpected or concurrently replaced group must fall back to stock
parsing, including its damage path. Keep report, retirement, and
sync behavior. This is not a skip-CRC proposal.

Compare stock, MA2932 no-lookups, and validate-only on generations
alone and with independently live bodies elsewhere. Preserve exact
physical trees, reports, signed reads and explicit tomb precedence.
Require a repeat against the same prior control before selecting.
