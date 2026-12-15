# MA3678: exact sparse heads for bounded Zstd rank restarts

DF107 kept window-sized hash width to preserve ranking and
the 64-link bound. Key each sparse slot by the same full hash
rather than narrowing it. For a short actual restart reach
test an open-addressed temporary table limited by span.
Promote if the exact table fills. Long or full-stream work
stays dense; no persistent changes and no cross-request pool.
Price byte-exact native 4 KiB compressed-range replay on two
real families, with unchanged codes, collision/order and
uint32 sentinel witnesses. A lightweight standalone model
checks probe counts and nominal bytes without a cloud compiler;
it is not a measurement of serving or allocations.

Both slot operations are bounded to 32 probes. A put that
cannot land within that cap promotes all nonempty keys with
their exact values. Record promotions explicitly instead of
concealing their added allocation. A deterministic independent
model gives nominal hash-table bytes of 1 MiB at 65,536 visited
positions, versus 16 MiB for the dense window's head table;
these calculations exclude the other arrays and predict no
latency result.
