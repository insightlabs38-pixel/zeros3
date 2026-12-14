# MA2934 · Bound scratch in offline copy proof

Closed DF91's two same-tier carry proof loops ask casReadH for verified
payloads and discard those bytes. Reuse its existing per-worker scratch
without changing any validation, error, duplicate fallback, output
order, or unpack/repack bytes. Do not touch the tier-placement path:
copyAtTier currently reads with nil handles and the deep block-table
policy differs once a maintenance handle is passed. Do not use borrowed
scratch in readers whose bytes escape to an encoder.

Compare outside-copy proof and final replacement proof separately;
the outside-copy arm needs surviving verified duplicates to show a
benefit. Keep at most two worker buffers per active phase. Include raw,
ordinary compression, blocked payload proof and signed reconstruction;
keep explicitly proven raw carry as an unchanged control.
