# MA3017 · Seal exact fused ordered-diff comparison

Keep the independently measured MA3014 equal-row fast path.
MA3016's reservation may be included only if it materially
reduces repeated-row allocation while equal-unique and
late-switch CPU ratios are ≤1.05× or within 3% of the paired
A/A median. Require at least 50% lower repeated-row allocation. Otherwise
leave allocation reservation unchanged. Strip toggles and
run independent diff arithmetic, archive signed descriptors,
parallel remote read/error attribution, race and both builds.
No network or wire changes.
