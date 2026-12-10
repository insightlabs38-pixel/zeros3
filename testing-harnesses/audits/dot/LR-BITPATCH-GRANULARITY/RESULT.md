# 16 KiB bit-patch frames trade roughly 0.5–0.6% modeled space for lower 4 KiB read work

All 11,520 sampled exact clipped outputs and each independently decoded frame matched. Public gzip releases for jq, nginx and curl; current 32 KiB baseline and 16/8/4 KiB counterfactuals, actual source CDC geometry, both source strides. Price the candidate record including per-frame digest/member geometry by the engine own-byte rule. Alternative sizes here are not accepted current wire records. Source member lengths are a work proxy, not actual returned pack bytes.

| Stride-4 family | 16 KiB owned-byte premium vs 32 KiB | 4 KiB range p95 unique source member bytes |
| --- | ---: | ---: |
| jq | +0.59% | 260 → 221 KB (−15%) |
| nginx | +0.58% | 507 → 407 KB (−20%) |
| curl | +0.50% | 548 → 369 KB (−33%) |

In all three, 4 KiB request p95 authenticated replay bytes and required program bytes approximately halved at 16 KiB. Smaller settings saved more work but raised modeled cost about 1.5–1.8% at 8 KiB and 3.5–4.1% at 4 KiB. Denser source indexing occasionally increased the required source footprint even when it reduced program storage. Advance only the 16/32 KiB comparison to paired native packed/signed measurements in isolated stores. No format or policy change.
