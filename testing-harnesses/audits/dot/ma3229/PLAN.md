# MA3229: Reopen a short expiry journal group before acknowledgment

Capture a disposable store copy after the grouped expiry bytes are
written but before sync/ack. Replay copies cut inside the first frame,
right after one complete frame, and seven bytes before the full end;
include the full pre-ack byte control. Verify exact membership and
acknowledged unrelated survivors in both J1 and grouped J2, explicitly
allowing complete legacy prefixes. This models byte cuts, not arbitrary
device failures or all-platform power loss.
