# MA3942: count competing rewrites, not zero-cost dead packs
MA3918's largest controls had many dead candidates but did not
actually rewrite retained records. Build separate many-pack fixtures
with >12 total candidates and real rewrite work: one where ≤12
partially dead packs compete, another where >12 actually compete.
Only the first may take the bounded subset search; dead packs stay
zero-cost unconditional, existing stage-price semantics unchanged.
Compare precise budget, allocation blocks, transient writes and
deep reopened survivor parity. Experimental, unchanged default.
