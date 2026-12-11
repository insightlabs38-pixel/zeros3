# MA1345: qualified one-pass sampler for dense fully live raw packs

Independent patch against integrated DF71/72. Eligibility is
restricted to fully live, fully raw packs with at least 2,048
records. Other packs use the original sampler. Dense packs scan
the checked index once, retain only the digests for exact
duplicate rejection, and collect the same sampled records in
the same deterministic order. A discrepant live-total count
falls back to the original sampler.

There is no codec, format, budget, compression decision or
maintenance default change. MA1344 measured 44–50% less
allocation across three real store lanes, including V1 and V2
pack headers, and better wall in 16/21 pairs. Probe estimates
and payload counts were exact. This is not a cold-device claim.

Nine focused groups passed normally and with race detection,
including genuine DF72 compression and abstention, online reads
and writes during compression, selector budgets, mixed sources,
and producer identity. Both Linux builds passed; producer keys
are unchanged and zero-fuzz reconstruction matched the tested
source. The clean engine patch is reusable; no protected
branch was modified.
