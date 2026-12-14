# MA3089 · Lean history bookkeeping without widening fresh-commit state

MA3085 unified the root and pending-history maps and saved allocation
on histories, but the fresh-insert control was slower and allocated
more bytes. Preserve the visible-root map's exact value type. Compare
a guard that skips history lookup when no prior object exists and a
separate lean history map keyed by the already-available bucket/key
tuple, retaining the exact pending pointer instead of another scoped
string and history slice. Keep unchanged A/A, durable grouped/conditional
results and verified reopened payload/history. Do not infer a broad
speedup if the fresh-only or repeated-key controls regress.
