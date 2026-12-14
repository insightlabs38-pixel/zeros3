# LR821 · Two-opportunity expiry resolves smaller-reclaim debt in the model

On six previously unused seeds, deferring tiny stale record-only
groups for two maintenance opportunities reduced modeled active
copying 32.0–33.1% in both stable-hot and both rotating-hot cases.
Uniform traces were unchanged. After six no-write passes, final
modeled block usage was identical in all six, every live generation
matched exact replay, and no tomb inventory remained in either arm.
Some work shifted to the first two idle calls (up to 4.12 MB in
one call). That cost matters for maintenance latency.

Four opportunities was more aggressive (37.5–39.3% less copying
on hot active traces), but deferred more expensive passes later
into the idle interval. Prefer the two-call hypothesis for any
subsequent native trial. These are paired deterministic model
results. Current engine waits only for the tested spotless guard;
no policy default change. The [native floor holdout](../ma2910/PLAN.md)
will determine whether a deadline trial is worth running.

Reproduce with `node lr821/model.js`; raw outcomes include the
number of groups selected after their deadline in `raw/hosted-result.json`.

The timer starts only after a group's actual stock-threshold eligibility.
Moving that check before setting the timer reproduced every previously
published metric across all twelve deadline-arm runs; no result changed.
