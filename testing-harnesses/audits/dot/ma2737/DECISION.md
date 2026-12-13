# Stage-cap progress without an engine change

Build two actual retained/pruned object stores with the same pack target
but raw and compressed sources. Copy each for a same-stage-cap control:
unbounded input (three expected atomic deferrals), at most two source
packs, and an input-byte cap initially 128 KiB and halved only after a
staging deferral. Never remove an input pack on a failed attempt, never
exceed the stage cap, and require bounded arms to converge and preserve
all 64 object payloads after reopen. Compare passes, output pack count,
and logical file bytes, not time. A successful pass can retire fewer
packs and leave more output tails, so do not call a bounded pass free.
