# Compare a single validated frame's write without an extra copy

The usual direct grouped authority publication supplies one owned
frame. When its parsed length matches the input, test using the
same frame buffer for the existing synchronous writer and a
one-entry stack index. Also cover a single oversized first frame
when the following record does not fit the current window.
Malformed/fallback and multiframe boundaries keep the old path.
Record borrow coverage separately. Exact group files and reopened
winners/retirements are mandatory. Never use a borrowed input as
the reusable owned output buffer from MA2748.
