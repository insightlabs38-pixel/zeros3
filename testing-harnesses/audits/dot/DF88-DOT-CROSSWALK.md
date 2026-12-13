# DF88 independent review crosswalk

The DF88 owner branch claimed the exact DF86/87 close. This is a
read-only crosswalk for useful independent audit patches, not claim
of DF88 completion or permission to change its branch.

| DF88 concern | Independent evidence/experiments | Still not answered |
|---|---|---|
| Full Verify memory | MA2557 sealed conservative pass allocations; MA2561 omits two unused digest indexes (~20.6 MB cumulative allocation on 120k); MA2562 selects only actual representation jobs (~16 MB) | MA2566 verified the combined 37 MB allocation saving; no global memory bound, independent-copy policy unchanged |
| Proof event metadata | MA2554 bounded sparse read slots matched the exact late shared-read errors; MA2564 checks construction-time location work; LR753 separates compact final schedule from its build peak | Neither proof scheduling nor old hooks are fully proven equivalent for every late observation interval by these experiments |
| Remote lifecycle | MA2565 is testing existing settle horizons and partial-completion wakeups; MA2563 is testing direct single-run completion against identical signed transfers | Neither repairs close, scopes a shutdown fence, nor qualifies reservation admission |
| Transfer work | MA2537 projected+compressed source describes under throttling; MA2538/39 sealed typed allocation changes | No evidence here that all retained sync descriptors are bounded or that acknowledgement/conflict policies are equivalent |
| Authority replication | Previously published native destination projection explicitly leaves closure transport separate | Cannot substitute a cheap stock checksum or per-object acknowledgement for independently verified authority publication |

The official closure pin is 3031590e6, engine 537af41e. The audit
branch protects the existing reads, checks, diagnostic order and
format; it does not write to DF88. Do not reclassify the pair's two
flaky validation results as fixed based on these targeted tests.

DF88's section-1 implementation is active at `d393d9458c` (engine
`9ef84a7b`) and is not yet an integration close. MA2569 independently
models the counter race and its guarded abstract counterpart; it
does not reproduce a native failure, validate DF88's cache-lifetime
fence, or change the owner's source.

[MA2570](ma2570/README.md) independently confirmed a lifecycle
regression in exactly d393d9458c: closing one local handle canceled
another open handle's admitted cached range in three of three trials,
versus zero of three at the predecessor. The researcher-controlled
40 ms grace makes the ordering deterministic; it does not estimate
field frequency. The surviving handle fetched the correct object
bytes afterward. Isolate same-root handle lifetimes before using
the new cancellation as evidence that all shutdown cases are fixed.

The independent [MA2575 fix](ma2575/README.md) preserves the shared
client across nonfinal handle close and leaves the final tracked
drain in place. In the exact preview, the peer's cached signed read
finished with the correct bytes in both focus rounds and under the
race detector; disk restart and targeted fault checks passed.

The [MA2577 follow-up](ma2577/README.md) ran the seven unchanged
section-1 owner tests and five targeted races against the
independent lifetime patch; all passed. It does not qualify the
rest of DF88 or replace either mandatory release validation lane.
