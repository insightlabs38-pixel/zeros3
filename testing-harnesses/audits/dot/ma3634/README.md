# MA3634: actual frame reuse preserves journal bytes and retry
Native v1/J2 on exact cloned local stores. Existing
format barrier and ordered serial commit remain. Each
callback parses the frame and waits for the journal
operation/application before the emitter reuses scratch.
Tested ordinary and race with 180 historical removals over
multiple frames in both layouts.

Exact pre-retry and final journal bytes matched stock on
normal apply and controlled second journal-sync rejection.
One frame counted durable at the failure, partial reopen
reconstructed a protected prefix, retry converged to one
retained per key and exact current bytes across 60 keys.
This is an injected process-level error model, not a
power-loss or throughput result. MA3646 checks the clean
default guard with actual 8,320 selected archive rows.
